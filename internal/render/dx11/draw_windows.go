package dx11

/*
#cgo LDFLAGS: -ld3dcompiler
#include "device_windows.h"
*/
import "C"

import (
	_ "embed"
	"fmt"
	"math/bits"
	"runtime"
	"slices"
	"unsafe"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
)

//go:embed draw.hlsl
var drawShader string

//go:embed depth.hlsl
var depthShader string

// Vertex is in object space for DrawMesh and Direct3D clip space for Draw.
type Vertex struct {
	Position    [4]float32
	Normal      [3]float32
	UV          [2]float32
	UV2         [2]float32
	Color       [4]float32
	Flat        float32
	LabelDepth  float32
	Weights     [3]float32
	Bones       [3]uint32
	TextureSlot uint32
}

// StaticVertex contains the authored attributes of an unskinned world mesh.
type StaticVertex struct {
	Position [3]float32
	Normal   [3]float32
	UV       [2]float32
	UV2      [2]float32
}

// Native uploads copy vertex values directly, so enforce the shared layouts.
var (
	_ [unsafe.Sizeof(StaticVertex{})]byte          = [unsafe.Sizeof(C.GXDX11StaticVertex{})]byte{}
	_ [unsafe.Offsetof(StaticVertex{}.Normal)]byte = [unsafe.Offsetof(C.GXDX11StaticVertex{}.normal)]byte{}
	_ [unsafe.Offsetof(StaticVertex{}.UV)]byte     = [unsafe.Offsetof(C.GXDX11StaticVertex{}.uv)]byte{}
	_ [unsafe.Offsetof(StaticVertex{}.UV2)]byte    = [unsafe.Offsetof(C.GXDX11StaticVertex{}.uv2)]byte{}
	_ [unsafe.Sizeof(Vertex{})]byte                = [unsafe.Sizeof(C.GXDX11Vertex{})]byte{}
	_ [unsafe.Offsetof(Vertex{}.Normal)]byte       = [unsafe.Offsetof(C.GXDX11Vertex{}.normal)]byte{}
	_ [unsafe.Offsetof(Vertex{}.UV)]byte           = [unsafe.Offsetof(C.GXDX11Vertex{}.uv)]byte{}
	_ [unsafe.Offsetof(Vertex{}.UV2)]byte          = [unsafe.Offsetof(C.GXDX11Vertex{}.uv2)]byte{}
	_ [unsafe.Offsetof(Vertex{}.Color)]byte        = [unsafe.Offsetof(C.GXDX11Vertex{}.color)]byte{}
	_ [unsafe.Offsetof(Vertex{}.Flat)]byte         = [unsafe.Offsetof(C.GXDX11Vertex{}.flat)]byte{}
	_ [unsafe.Offsetof(Vertex{}.LabelDepth)]byte   = [unsafe.Offsetof(C.GXDX11Vertex{}.label_depth)]byte{}
	_ [unsafe.Offsetof(Vertex{}.Weights)]byte      = [unsafe.Offsetof(C.GXDX11Vertex{}.weights)]byte{}
	_ [unsafe.Offsetof(Vertex{}.Bones)]byte        = [unsafe.Offsetof(C.GXDX11Vertex{}.bones)]byte{}
	_ [unsafe.Offsetof(Vertex{}.TextureSlot)]byte  = [unsafe.Offsetof(C.GXDX11Vertex{}.texture_slot)]byte{}
)

// Texture is an immutable shader resource owned by its caller.
type Texture struct {
	device   *Device
	bytes    uint64
	view     *C.ID3D11ShaderResourceView
	borrowed bool
}

func (d *Device) initDepthReader() error {
	var diagnostics *C.ID3DBlob
	result := C.gx_dx11_init_depth_reader(d.native, (*C.char)(unsafe.Pointer(unsafe.StringData(depthShader))), C.size_t(len(depthShader)), &diagnostics)
	return shaderError("initialize depth reader", result, diagnostics)
}

func (d *Device) initDraw() error {
	var diagnostics *C.ID3DBlob
	result := C.gx_dx11_init_draw(d.native, (*C.char)(unsafe.Pointer(unsafe.StringData(drawShader))), C.size_t(len(drawShader)), &diagnostics)
	return shaderError("initialize draw pipeline", result, diagnostics)
}

func shaderError(operation string, result C.HRESULT, diagnostics *C.ID3DBlob) error {
	if diagnostics != nil {
		defer C.gx_dx11_release_blob(diagnostics)
	}
	err := check(operation, result)
	if err != nil && diagnostics != nil {
		return fmt.Errorf("%w: %s", err, C.GoString(C.gx_dx11_blob_text(diagnostics)))
	}
	return err
}

// UploadTexture preserves the authored mip chain and uploads supported BC formats directly.
func (d *Device) UploadTexture(source img.Texture) (*Texture, error) {
	chain := source.DDS
	if chain == nil && source.RGBA != nil {
		rgba := source.RGBA
		chain = &img.DDS{W: rgba.W, H: rgba.H, Levels: [][]byte{rgba.Pix}}
	}
	if d.native.swap == nil || chain == nil || !validSize(chain.W, chain.H) ||
		len(chain.Levels) == 0 || len(chain.Levels) > bits.Len(uint(max(chain.W, chain.H))) {
		return nil, fmt.Errorf("DX11 upload requires an open device and a valid mip chain")
	}
	format := C.DXGI_FORMAT(C.DXGI_FORMAT_R8G8B8A8_UNORM)
	blockBytes := 0
	switch chain.Format {
	case img.FormatRGBA:
	case img.FormatDXT1:
		format, blockBytes = C.DXGI_FORMAT_BC1_UNORM, 8
	case img.FormatDXT3:
		format, blockBytes = C.DXGI_FORMAT_BC2_UNORM, 16
	case img.FormatDXT5:
		format, blockBytes = C.DXGI_FORMAT_BC3_UNORM, 16
	default:
		return nil, fmt.Errorf("DX11 unsupported texture format %d", chain.Format)
	}
	decode := blockBytes != 0 && (chain.W%4 != 0 || chain.H%4 != 0)
	if decode {
		format = C.DXGI_FORMAT_R8G8B8A8_UNORM
	}

	var pinned runtime.Pinner
	defer pinned.Unpin()
	levels := make([]C.D3D11_SUBRESOURCE_DATA, len(chain.Levels))
	var bytes uint64
	for i, pixels := range chain.Levels {
		width, height := max(1, chain.W>>i), max(1, chain.H>>i)
		pitch, rows := width*4, height
		if decode {
			var err error
			pixels, err = chain.LevelRGBA(i)
			if err != nil {
				return nil, fmt.Errorf("DX11 decode mip %d: %w", i, err)
			}
		} else if blockBytes != 0 {
			pitch, rows = ((width+3)/4)*blockBytes, (height+3)/4
		}
		if len(pixels) != pitch*rows {
			return nil, fmt.Errorf("DX11 invalid pixel data for mip %d", i)
		}
		bytes += uint64(len(pixels))
		pinned.Pin(&pixels[0])
		levels[i].pSysMem = unsafe.Pointer(&pixels[0])
		levels[i].SysMemPitch = C.UINT(pitch)
	}
	texture := new(Texture)
	result := C.gx_dx11_texture(d.native, C.UINT(chain.W), C.UINT(chain.H), format, C.UINT(len(levels)), &levels[0], &texture.view)
	if err := check("upload texture", result); err != nil {
		return nil, err
	}
	texture.device, texture.bytes = d, bytes
	d.assetMemory.Textures += bytes
	return texture, nil
}

func (t *Texture) Close() {
	if t.view != nil {
		if !t.borrowed {
			C.gx_dx11_release_texture(t.view)
			if t.device != nil {
				t.device.assetMemory.Textures -= t.bytes
				t.device, t.bytes = nil, 0
			}
		}
		t.view = nil
	}
}

// Draw submits textured triangles. Opaque geometry can enable depth testing;
// with depth disabled the draw is composited over the back buffer.
func (d *Device) Draw(vertices []Vertex, texture *Texture, depth bool) error {
	if len(vertices) == 0 {
		return nil
	}
	if len(vertices)%3 != 0 || len(vertices) > 1<<24 || texture == nil || texture.view == nil {
		return fmt.Errorf("DX11 draw requires complete triangles and an open texture")
	}
	var enableDepth C.BOOL
	if depth {
		enableDepth = 1
	}
	return check("draw triangles", C.gx_dx11_draw(d.native, (*C.GXDX11Vertex)(unsafe.Pointer(&vertices[0])), C.UINT(len(vertices)), texture.view, enableDepth))
}

// Mesh keeps immutable indexed geometry on the device.
type Mesh struct {
	staticGeometry C.BOOL
	device         *Device
	bytes          uint64
	vertex, index  *C.ID3D11Buffer
	count          C.UINT
	borrowed       bool
	mapVertices    []MapVertex
	mapIndices     []uint32
	terrainSource  []uint32
	terrainRanges  []IndexRange
	terrainIndex   *C.ID3D11Buffer
	terrainCount   C.UINT
}

func (d *Device) UploadMesh(vertices []Vertex, indices []uint32) (*Mesh, error) {
	return d.uploadMesh(unsafe.Pointer(unsafe.SliceData(vertices)), len(vertices), unsafe.Sizeof(Vertex{}), indices)
}

func (d *Device) uploadStaticMesh(vertices []StaticVertex, indices []uint32) (*Mesh, error) {
	mesh, err := d.uploadMesh(unsafe.Pointer(unsafe.SliceData(vertices)), len(vertices), unsafe.Sizeof(StaticVertex{}), indices)
	if err == nil {
		mesh.staticGeometry = 1
	}
	return mesh, err
}

func (d *Device) uploadMesh(vertices unsafe.Pointer, vertexCount int, stride uintptr, indices []uint32) (*Mesh, error) {
	if d.native.swap == nil || vertexCount == 0 || vertexCount > 1<<24 ||
		len(indices) == 0 || len(indices) > 1<<26 || len(indices)%3 != 0 {
		return nil, fmt.Errorf("DX11 mesh requires an open device and complete indexed triangles")
	}
	for _, index := range indices {
		if index >= uint32(vertexCount) {
			return nil, fmt.Errorf("DX11 mesh index %d exceeds vertex count %d", index, vertexCount)
		}
	}
	mesh := &Mesh{count: C.UINT(len(indices))}
	result := C.gx_dx11_mesh(d.native, vertices, C.UINT(vertexCount), C.UINT(stride),
		(*C.UINT)(unsafe.Pointer(&indices[0])), mesh.count, &mesh.vertex, &mesh.index)
	if err := check("upload mesh", result); err != nil {
		return nil, err
	}
	mesh.device = d
	mesh.bytes = uint64(vertexCount)*uint64(stride) + uint64(len(indices))*4
	d.assetMemory.Meshes += mesh.bytes
	return mesh, nil
}

// UploadMapMesh retains static geometry for ordered map batches.
func (d *Device) UploadMapMesh(vertices []StaticVertex, indices []uint32) (*Mesh, error) {
	mesh, err := d.uploadStaticMesh(vertices, indices)
	if err == nil && len(indices) <= MaxMapIndices {
		mesh.mapVertices = make([]MapVertex, len(vertices))
		for i, v := range vertices {
			mesh.mapVertices[i] = MapVertex{
				{v.Position[0], v.Position[1], v.Position[2], v.UV[0]},
				{v.Normal[0], v.Normal[1], v.Normal[2], v.UV[1]},
			}
		}
		mesh.mapIndices = slices.Clone(indices)
	}
	return mesh, err
}

// UploadSkinMesh retains attributes for the packed crowd path.
func (d *Device) UploadSkinMesh(vertices []Vertex, indices []uint32) (*Mesh, error) {
	mesh, err := d.UploadMesh(vertices, indices)
	if err == nil && d.CanCompactMap() && len(indices) <= MaxMapIndices {
		mesh.mapVertices = make([]MapVertex, len(vertices)*2)
		for i, v := range vertices {
			mesh.mapVertices[i*2] = MapVertex{
				{v.Position[0], v.Position[1], v.Position[2], v.UV[0]},
				{v.Normal[0], v.Normal[1], v.Normal[2], v.UV[1]},
			}
			mesh.mapVertices[i*2+1] = MapVertex{
				{v.Weights[0], v.Weights[1], v.Weights[2], float32(v.Bones[0])},
				{float32(v.Bones[1]), float32(v.Bones[2]), 0, 0},
			}
		}
		mesh.mapIndices = slices.Clone(indices)
	}
	return mesh, err
}

func (m *Mesh) MapGeometry() ([]MapVertex, []uint32) {
	return m.mapVertices, m.mapIndices
}

// UploadTerrainMesh retains the original indices to compact visible cell ranges.
func (d *Device) UploadTerrainMesh(vertices []StaticVertex, indices []uint32) (*Mesh, error) {
	mesh, err := d.uploadStaticMesh(vertices, indices)
	if err == nil {
		mesh.terrainSource = slices.Clone(indices)
	}
	return mesh, err
}

// StreamMesh uploads transient geometry. Draw the returned mesh before the
// next vertex upload on this device, which can reuse the same buffer storage.
func (d *Device) StreamMesh(vertices []Vertex, indices []uint32) (*Mesh, error) {
	if len(vertices) == 0 || len(vertices) > 1<<24 || len(indices) == 0 || len(indices) > 1<<26 || len(indices)%3 != 0 {
		return nil, fmt.Errorf("DX11 stream requires complete indexed triangles")
	}
	for _, index := range indices {
		if index >= uint32(len(vertices)) {
			return nil, fmt.Errorf("DX11 stream index %d exceeds vertex count %d", index, len(vertices))
		}
	}
	count := C.UINT(len(indices))
	result := C.gx_dx11_stream_mesh(d.native, (*C.GXDX11Vertex)(unsafe.Pointer(&vertices[0])), C.UINT(len(vertices)),
		(*C.UINT)(unsafe.Pointer(&indices[0])), count)
	if err := check("stream mesh", result); err != nil {
		return nil, err
	}
	return &Mesh{vertex: d.native.vertices, index: d.native.indices, count: count, borrowed: true}, nil
}

func (m *Mesh) Close() {
	if m.borrowed {
		*m = Mesh{}
		return
	}
	if m.vertex != nil {
		m.device.assetMemory.Meshes -= m.bytes
		C.gx_dx11_release_buffer(m.vertex)
		C.gx_dx11_release_buffer(m.index)
		if m.terrainIndex != nil {
			m.device.assetMemory.TerrainSelections -= uint64(m.terrainCount) * 4
			C.gx_dx11_release_buffer(m.terrainIndex)
		}
		*m = Mesh{}
	}
}

type SceneStyle struct {
	World                           [16]float32
	ViewDepth, LightAmbient         [4]float32
	FogStartColor, ClipPlane        [4]float32
	FogEnd, CorpseFade              float32
	Lit, ReplaceAlpha, ReverseDepth bool
}

func (s SceneStyle) apply(c *C.GXDX11DrawConstants) {
	for i, v := range s.World {
		c.world[i] = C.float(v)
	}
	for i, v := range s.ViewDepth {
		c.view_depth[i] = C.float(v)
		c.light_ambient[i] = C.float(s.LightAmbient[i])
		c.fog_start_color[i] = C.float(s.FogStartColor[i])
		c.clip_plane[i] = C.float(s.ClipPlane[i])
	}
	c.fog_end, c.corpse_fade = C.float(s.FogEnd), C.float(s.CorpseFade)
	if s.Lit {
		c.lit = 1
	}
	if s.ReverseDepth {
		c.reverse_depth = 1
	}
	if s.ReplaceAlpha {
		c.replace_alpha = 1
	}
}

type Instance struct {
	Transform, World [16]float32
	ViewDepth, Tint  [4]float32
	Palette          [4]int32
}

const MaxInstances = C.GX_DX11_MAX_INSTANCES

type MeshStyle struct {
	MapTextures                     []*Texture
	MapEffects, MapSkin, MapCloth   bool
	MapAtlas                        *MapAtlas
	MapMaxIndices                   uint32
	CrowdSkin, ClothPose            bool
	WaterBackground                 *Texture
	WaterNormals                    [2]*Texture
	WaterTime                       float32
	WaterBelow                      bool
	Reflection                      *Texture
	ReflectionWeight                float32
	ShadowMode                      uint32
	CullBack, PointMip              bool
	Instances                       []Instance
	Scene                           SceneStyle
	TileSize                        float32
	EffectBlend                     bool
	EffectSource, EffectDestination int32
	UVOffset                        [2]float32
	Lightmap                        *Texture
	NoDepth                         bool
	Additive                        bool
	Tint                            [4]float32
	AlphaRef                        float32
	Blend                           bool
	Repeat                          bool
	BoneCount                       uint32
}

// DrawMesh transforms object positions with a column-major matrix and depth-tests the result.
func (d *Device) DrawMesh(mesh *Mesh, texture *Texture, clipFromObject [16]float32, style MeshStyle) error {
	if mesh == nil || (mesh.vertex == nil && style.MapAtlas == nil) || (texture != nil && texture.view == nil) {
		return fmt.Errorf("DX11 indexed draw requires an open mesh and any supplied texture")
	}
	constants := C.GXDX11DrawConstants{alpha_ref: C.float(style.AlphaRef), bone_count: C.UINT(style.BoneCount), tiled_diffuse: C.float(style.TileSize)}
	for i, v := range clipFromObject {
		constants.transform[i] = C.float(v)
	}
	for i, v := range style.Tint {
		constants.tint[i] = C.float(v)
	}
	style.Scene.apply(&constants)
	constants.shadow_mode = C.UINT(style.ShadowMode)
	constants.uv_offset = [2]C.float{C.float(style.UVOffset[0]), C.float(style.UVOffset[1])}
	var water *C.GXDX11Water
	if style.Reflection != nil && style.Reflection.view != nil {
		water = &C.GXDX11Water{reflection: style.Reflection.view}
		constants.water_reflect = C.float(style.ReflectionWeight)
		constants.water_viewport[0] = 1 / C.float(d.native.width)
		constants.water_viewport[1] = 1 / C.float(d.native.height)
		if style.WaterBackground != nil {
			water.background = style.WaterBackground.view
		}
		if style.WaterBelow {
			constants.water_below = 1
		}
		a, b := style.WaterNormals[0], style.WaterNormals[1]
		if a != nil && a.view != nil && b != nil && b.view != nil && (style.WaterBelow || water.background != nil) {
			water.normal_a, water.normal_b = a.view, b.view
			constants.water_normals = 1
			constants.water_time = C.float(style.WaterTime)
		}
	}
	var light *C.ID3D11ShaderResourceView
	if style.Lightmap != nil && style.Lightmap.view != nil {
		light = style.Lightmap.view
		constants.lightmapped = 1
	}
	blend := C.int(-1)
	if style.Blend {
		blend = 0
		if style.Additive {
			blend = 2
		}
	}
	var repeat, noDepth C.BOOL
	if style.Repeat {
		repeat = 1
	}
	if style.NoDepth {
		noDepth = 1
	}
	var diffuse *C.ID3D11ShaderResourceView
	if texture != nil {
		diffuse = texture.view
	}
	source, destination := C.int(-1), C.int(-1)
	if style.EffectBlend {
		source, destination = C.int(style.EffectSource), C.int(style.EffectDestination)
		switch source {
		case 11:
			source, destination = 4, 5
		case 12:
			source, destination = 5, 4
		default:
			if destination >= 11 {
				destination -= 7
			}
		}
	}
	var instances *C.GXDX11Instance
	limit := MaxInstances
	if style.MapMaxIndices != 0 {
		limit = C.GX_DX11_MAX_MAP_PLACEMENTS
	}
	if len(style.Instances) > limit {
		return fmt.Errorf("DX11 mesh batch exceeds %d instances", limit)
	}
	if len(style.Instances) != 0 {
		constants.use_instances = 1
		if style.CrowdSkin {
			constants.crowd_skin = 1
		}
		if style.ClothPose {
			constants.crowd_skin = 2
		}
		instances = (*C.GXDX11Instance)(unsafe.Pointer(&style.Instances[0]))
	}
	var cullBack, pointMip C.BOOL
	if style.CullBack {
		cullBack = 1
	}
	if style.PointMip {
		pointMip = 1
	}
	const maxSlots = MaxMapTextures
	var slots **C.ID3D11ShaderResourceView
	if len(style.MapTextures) > maxSlots || len(style.MapTextures) != 0 && instances == nil {
		return fmt.Errorf("DX11 map batch requires placements and at most %d materials", maxSlots)
	}
	if len(style.MapTextures) != 0 {
		var views [maxSlots]*C.ID3D11ShaderResourceView
		for i, t := range style.MapTextures {
			if t == nil || t.view == nil {
				return fmt.Errorf("DX11 map material %d is closed", i)
			}
			views[i] = t.view
		}
		slots = &views[0]
		constants.map_batch = 1
		if style.MapEffects {
			constants.packed_crowd_mode = 1
		}
		if style.MapSkin {
			constants.packed_crowd_mode = 2
			constants.crowd_skin = 1
		}
		if style.MapCloth {
			constants.packed_crowd_mode = 3
			constants.crowd_skin = 1
		}
		if style.MapMaxIndices != 0 {
			constants.map_batch, constants.map_max_indices = 2, C.UINT(style.MapMaxIndices)
			if len(style.Instances) > MaxInstances {
				constants.map_batch = 3
			}
		}
	}
	var atlas *C.ID3D11ShaderResourceView
	if style.MapAtlas != nil {
		atlas = style.MapAtlas.view
	}
	return check("draw indexed mesh", C.gx_dx11_draw_mesh(d.native, mesh.vertex, mesh.index, mesh.count, mesh.staticGeometry, diffuse, light, water, &constants, blend, repeat, noDepth, source, destination, cullBack, pointMip, instances, C.UINT(len(style.Instances)), slots, C.UINT(len(style.MapTextures)), atlas))
}

type SpriteStyle struct {
	Textures  []*Texture
	NameDepth bool
	Circle    [4]float32
	Portrait  int32
	Grayscale bool
	Repeat    bool
	Blend     uint8
}

// ScreenVertex matches the shared UI geometry, in logical pixels.
type ScreenVertex struct {
	Position, UV [2]float32
	Color        [4]float32
	Label        [2]float32
	TextureSlot  uint32
}

var (
	_ [unsafe.Sizeof(ScreenVertex{})]byte               = [unsafe.Sizeof(C.GXDX11ScreenVertex{})]byte{}
	_ [unsafe.Offsetof(ScreenVertex{}.UV)]byte          = [unsafe.Offsetof(C.GXDX11ScreenVertex{}.uv)]byte{}
	_ [unsafe.Offsetof(ScreenVertex{}.Color)]byte       = [unsafe.Offsetof(C.GXDX11ScreenVertex{}.color)]byte{}
	_ [unsafe.Offsetof(ScreenVertex{}.Label)]byte       = [unsafe.Offsetof(C.GXDX11ScreenVertex{}.label)]byte{}
	_ [unsafe.Offsetof(ScreenVertex{}.TextureSlot)]byte = [unsafe.Offsetof(C.GXDX11ScreenVertex{}.texture_slot)]byte{}
)

// DrawSprites submits an ordered batch of 2D triangles in clip coordinates.
func (d *Device) DrawSprites(vertices []Vertex, texture, mask *Texture, style SpriteStyle) error {
	return d.drawSprites(unsafe.Pointer(unsafe.SliceData(vertices)), len(vertices), [2]float32{}, texture, mask, style)
}

// DrawScreenSprites transforms logical pixels in the vertex shader.
func (d *Device) DrawScreenSprites(vertices []ScreenVertex, size [2]float32, texture, mask *Texture, style SpriteStyle) error {
	if size[0] <= 0 || size[1] <= 0 {
		return fmt.Errorf("DX11 sprite batch requires a positive screen size")
	}
	return d.drawSprites(unsafe.Pointer(unsafe.SliceData(vertices)), len(vertices), size, texture, mask, style)
}

func (d *Device) drawSprites(vertices unsafe.Pointer, count int, size [2]float32, texture, mask *Texture, style SpriteStyle) error {
	if count == 0 {
		return nil
	}
	if texture == nil || texture.view == nil || count%3 != 0 || count > 1<<24 {
		return fmt.Errorf("DX11 sprite batch requires complete triangles and an open texture")
	}
	constants := C.GXDX11DrawConstants{
		transform:   [16]C.float{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1},
		tint:        [4]C.float{1, 1, 1, 1},
		portrait:    C.float(style.Portrait),
		screen_size: [2]C.float{C.float(size[0]), C.float(size[1])},
	}
	for i, value := range style.Circle {
		constants.circle[i] = C.float(value)
	}
	if style.NameDepth {
		constants.name_depth = 1
		constants.name_depth_scale = [2]C.float{1, 1}
		if d.native.scaled_depth_sample != nil {
			constants.name_depth_scale = [2]C.float{
				C.float(d.native.scaled_depth_width) / C.float(d.native.width),
				C.float(d.native.scaled_depth_height) / C.float(d.native.height),
			}
		}
		if d.native.reverse_depth != 0 {
			constants.reverse_depth = 1
		}
	}
	if style.Grayscale {
		constants.grayscale = 1
	}
	var maskView *C.ID3D11ShaderResourceView
	if mask != nil {
		maskView = mask.view
	}
	var repeat C.BOOL
	if style.Repeat {
		repeat = 1
	}
	var slotViews [8]*C.ID3D11ShaderResourceView
	if len(style.Textures) > len(slotViews) {
		return fmt.Errorf("DX11 sprite batch exceeds %d textures", len(slotViews))
	}
	for i, slot := range style.Textures {
		if slot == nil || slot.view == nil {
			return fmt.Errorf("DX11 sprite batch texture %d is closed", i)
		}
		slotViews[i] = slot.view
	}
	if len(style.Textures) > 0 {
		constants.sprite_slots = 1
	}
	return check("draw sprites", C.gx_dx11_draw_sprites(d.native,
		vertices, C.UINT(count),
		texture.view, maskView, &slotViews[0], C.UINT(len(style.Textures)), &constants, C.UINT(style.Blend), repeat))
}

type IndexRange struct {
	First, Count uint32
}

type TerrainLayer struct {
	Tile, Mask *Texture
	TileSize   float32
	LayerBit   uint32
}

type TerrainStyle struct {
	Scene    SceneStyle
	TileSize float32
	LayerBit uint32
	Base     bool
}

// compactTerrain reuses the last visible index selection across material passes
// and frames. The original buffer still serves full and contiguous selections.
func (d *Device) compactTerrain(mesh *Mesh, ranges []IndexRange) error {
	if slices.Equal(ranges, mesh.terrainRanges) {
		return nil
	}
	d.terrainIndices = d.terrainIndices[:0]
	for _, span := range ranges {
		d.terrainIndices = append(d.terrainIndices, mesh.terrainSource[span.First:span.First+span.Count]...)
	}
	if len(d.terrainIndices) == 0 || len(d.terrainIndices) > 1<<26 {
		return fmt.Errorf("DX11 terrain selection requires valid triangles")
	}
	var replacement *C.ID3D11Buffer
	count := C.UINT(len(d.terrainIndices))
	if err := check("upload visible terrain indices", C.gx_dx11_terrain_indices(d.native,
		(*C.UINT)(unsafe.Pointer(&d.terrainIndices[0])), count, &replacement)); err != nil {
		return err
	}
	if mesh.terrainIndex != nil {
		C.gx_dx11_release_buffer(mesh.terrainIndex)
	}
	d.assetMemory.TerrainSelections += uint64(count) * 4
	d.assetMemory.TerrainSelections -= uint64(mesh.terrainCount) * 4
	mesh.terrainIndex, mesh.terrainCount = replacement, count
	mesh.terrainRanges = append(mesh.terrainRanges[:0], ranges...)
	return nil
}

// DrawTerrain binds the section material once and draws its visible cell ranges.
func (d *Device) DrawTerrain(mesh *Mesh, tile, mask, light, blocks *Texture, transform [16]float32, style TerrainStyle, ranges []IndexRange) (int, error) {
	return d.drawTerrain(mesh, tile, mask, light, blocks, transform, style, ranges, nil)
}

// DrawTerrainOverlays submits ordered layers over one indexed terrain selection.
func (d *Device) DrawTerrainOverlays(mesh *Mesh, layers []TerrainLayer, light, blocks *Texture, transform [16]float32, state SceneStyle, ranges []IndexRange) (int, error) {
	if len(layers) < 2 || len(layers) > 7 {
		return 0, fmt.Errorf("DX11 terrain overlay group requires 2 to 7 layers")
	}
	first := layers[0]
	return d.drawTerrain(mesh, first.Tile, first.Mask, light, blocks, transform,
		TerrainStyle{Scene: state, TileSize: first.TileSize, LayerBit: first.LayerBit}, ranges, layers)
}

func (d *Device) drawTerrain(mesh *Mesh, tile, mask, light, blocks *Texture, transform [16]float32, style TerrainStyle, ranges []IndexRange, layers []TerrainLayer) (int, error) {
	if mesh == nil || mesh.vertex == nil || tile == nil || tile.view == nil ||
		mask == nil || mask.view == nil || style.TileSize <= 0 {
		return 0, fmt.Errorf("DX11 terrain requires a mesh, mask, tile and positive tile size")
	}
	constants := C.GXDX11DrawConstants{tile_size: C.float(style.TileSize), alpha_ref: 7.5 / 255}
	for i, value := range transform {
		constants.transform[i] = C.float(value)
	}
	style.Scene.apply(&constants)
	var lightView, blocksView *C.ID3D11ShaderResourceView
	if light != nil && light.view != nil {
		constants.has_light = 1
		lightView = light.view
	}
	if blocks != nil && blocks.view != nil {
		constants.layer_bit = C.UINT(style.LayerBit)
		blocksView = blocks.view
	}
	blend := C.BOOL(1)
	if style.Base {
		blend = 0
		constants.alpha_ref = -1
		constants.layer_bit = 0
	}
	index, count := mesh.index, mesh.count
	var nativeRanges *C.GXDX11Range
	if len(ranges) != 0 {
		for _, span := range ranges {
			if span.First > uint32(mesh.count) || span.Count > uint32(mesh.count)-span.First {
				return 0, fmt.Errorf("DX11 terrain range %v exceeds mesh index count %d", span, mesh.count)
			}
		}
		if len(ranges) > 1 && mesh.terrainSource != nil {
			if err := d.compactTerrain(mesh, ranges); err != nil {
				return 0, err
			}
			index, count, ranges = mesh.terrainIndex, mesh.terrainCount, nil
		} else {
			nativeRanges = (*C.GXDX11Range)(unsafe.Pointer(&ranges[0]))
		}
	}
	var instances [7]Instance
	var tiles, masks [7]*C.ID3D11ShaderResourceView
	if len(layers) != 0 {
		if len(ranges) > 1 {
			return 0, nil
		}
		for i, layer := range layers {
			if layer.Tile == nil || layer.Tile.view == nil || layer.Mask == nil || layer.Mask.view == nil || layer.TileSize <= 0 {
				return 0, fmt.Errorf("invalid DX11 terrain overlay %d", i)
			}
			tiles[i], masks[i] = layer.Tile.view, layer.Mask.view
			instances[i].ViewDepth[0] = layer.TileSize
			if blocksView != nil {
				instances[i].Palette[0] = int32(layer.LayerBit)
			}
		}
		constants.terrain_layers = 1
	}
	return max(1, len(ranges)), check("draw terrain", C.gx_dx11_draw_terrain(d.native, mesh.vertex, index, count, mesh.staticGeometry,
		tile.view, mask.view, lightView, blocksView, &constants, blend, nativeRanges, C.UINT(len(ranges)), (*C.GXDX11Instance)(unsafe.Pointer(&instances[0])), &tiles[0], &masks[0], C.UINT(len(layers))))
}

// SetSkinPalette uploads the matrices for subsequent skinned draws.
func (d *Device) SetSkinPalette(palette *[256][16]float32) error {
	return check("upload skin palette", C.gx_dx11_palette(d.native, unsafe.Pointer(palette)))
}

func (d *Device) SetCrowdPalette(matrices [][16]float32) error {
	if len(matrices) == 0 || len(matrices) > 32768 {
		return fmt.Errorf("DX11 crowd palette requires 1–32768 matrices")
	}
	return check("upload crowd palette", C.gx_dx11_crowd_data(d.native,
		(*C.float)(unsafe.Pointer(&matrices[0])), C.UINT(len(matrices)*4)))
}

// SetClothPositions uploads the per-instance pose positions for the next cape batch.
func (d *Device) SetClothPositions(positions [][4]float32) error {
	if len(positions) == 0 || len(positions) > 1<<20 {
		return fmt.Errorf("DX11 cloak draw requires 1–1048576 positions")
	}
	return check("upload cloak positions", C.gx_dx11_crowd_data(d.native,
		(*C.float)(unsafe.Pointer(&positions[0])), C.UINT(len(positions))))
}
