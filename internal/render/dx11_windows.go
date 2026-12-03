package render

import (
	"fmt"
	"slices"
	"unsafe"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/render/dx11"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// UploadDX11Texture wraps a Direct3D resource in the shared asset handle.
func UploadDX11Texture(device *dx11.Device, source, pixels img.Texture, world bool) (*Texture, error) {
	native, err := device.UploadTexture(pixels)
	if err != nil {
		return nil, err
	}
	t := &Texture{alternate: native}
	if pixels.DDS != nil {
		t.W, t.H = pixels.DDS.W, pixels.DDS.H
	} else {
		t.W, t.H = pixels.RGBA.W, pixels.RGBA.H
	}
	if world {
		t.dx11World = true
		t.Opaque = img.Opaque(source)
		t.EmptyMask = !t.Opaque && img.TerrainMaskEmpty(source)
	}
	return t, nil
}

// NewDX11Mesh uploads GX geometry while retaining its bounds for scene culling.
func NewDX11Mesh(device *dx11.Device, vertices []Vertex, indices []uint32) (*Mesh, error) {
	return uploadDX11Mesh(device.UploadMapMesh, vertices, indices)
}

func NewDX11TerrainMesh(device *dx11.Device, vertices []Vertex, indices []uint32) (*Mesh, error) {
	return uploadDX11Mesh(device.UploadTerrainMesh, vertices, indices)
}

func uploadDX11Mesh(upload func([]dx11.StaticVertex, []uint32) (*dx11.Mesh, error), vertices []Vertex, indices []uint32) (*Mesh, error) {
	m := &Mesh{immutable: true}
	m.updateBounds(vertices)
	if len(vertices) == 0 || len(indices) == 0 {
		return m, nil
	}
	payload := make([]dx11.StaticVertex, len(vertices))
	for i, vertex := range vertices {
		payload[i] = dx11.StaticVertex{Position: vertex.Pos, Normal: vertex.Normal, UV: vertex.UV, UV2: vertex.UV2}
	}
	native, err := upload(payload, indices)
	if err != nil {
		return nil, err
	}
	m.alternate, m.Count = native, int32(len(indices))
	return m, nil
}

func fillDX11Vertices(payload []dx11.Vertex, vertices []Vertex) []dx11.Vertex {
	payload = slices.Grow(payload[:0], len(vertices))[:len(vertices)]
	for i, vertex := range vertices {
		payload[i] = dx11.Vertex{
			Position: [4]float32{vertex.Pos[0], vertex.Pos[1], vertex.Pos[2], 1},
			UV:       vertex.UV,
			Normal:   vertex.Normal,
			UV2:      vertex.UV2,
			Color:    [4]float32{1, 1, 1, 1},
		}
	}
	return payload
}

func drawDX11Mesh(device *dx11.Device, mesh *Mesh, texture *Texture, clipFromObject M4, style dx11ModelStyle, instances []dx11.Instance) error {
	if mesh == nil || mesh.Count == 0 {
		return nil
	}
	native, ok := mesh.alternate.(*dx11.Mesh)
	if !ok {
		return fmt.Errorf("DX11 draw requires a DX11 mesh")
	}
	diffuse := dx11Texture(texture)
	if texture != nil && diffuse == nil {
		return fmt.Errorf("DX11 draw requires a DX11 texture")
	}
	options := dx11.MeshStyle{
		ShadowMode: style.shadowMode, Scene: nativeDX11Scene(style.scene), Tint: style.tint, AlphaRef: style.alphaRef, Blend: style.blend, Additive: style.additive,
		TileSize: style.tileSize, CullBack: style.cullBack,
		PointMip:    texture != nil && texture.dx11World && !texture.vulkanBlendMips,
		Repeat:      style.tileSize > 0 || style.effectRepeat || (!style.effect && texture != nil && texture.repeat),
		EffectBlend: style.effect, EffectSource: style.effectSource, EffectDestination: style.effectDestination,
		NoDepth: style.noDepth, UVOffset: style.uvOffset, Lightmap: dx11Texture(style.lightmap),
		Reflection: dx11Texture(style.reflection), ReflectionWeight: style.reflectionWeight,
		WaterBackground: dx11Texture(style.waterBackground), WaterTime: style.waterTime, WaterBelow: style.waterBelow,
		WaterNormals: [2]*dx11.Texture{dx11Texture(style.waterNormals[0]), dx11Texture(style.waterNormals[1])},
	}
	if len(style.instances) == 0 {
		if err := device.DrawMesh(native, diffuse, clipFromObject, options); err != nil {
			return err
		}
		drawCalls++
		return nil
	}
	for start := 0; start < len(style.instances); start += dx11.MaxInstances {
		batch := style.instances[start:min(start+dx11.MaxInstances, len(style.instances))]
		options.Instances = instances[:len(batch)]
		for i, instance := range batch {
			options.Instances[i] = dx11.Instance{
				Transform: instance.transform, World: instance.world, ViewDepth: instance.viewDepth, Tint: instance.tint,
			}
		}
		if err := device.DrawMesh(native, diffuse, clipFromObject, options); err != nil {
			return err
		}
		drawCalls++
	}
	return nil
}

// NewDX11Scene3D uses the common camera and model submission path.
func NewDX11Scene3D(device *dx11.Device) *Scene3D {
	queueEffects, flushEffects, closeEffects := newDX11Effects(device)
	var terrainRanges []dx11.IndexRange
	var streamed []dx11.Vertex
	var instances [dx11.MaxInstances]dx11.Instance
	cloth, closeCloth := newDX11ClothBatch(device, instances[:])
	compactRanges := func(ranges []TerrainRange) []dx11.IndexRange {
		terrainRanges = slices.Grow(terrainRanges[:0], len(ranges))
		for _, span := range ranges {
			if n := len(terrainRanges); n > 0 && terrainRanges[n-1].First+terrainRanges[n-1].Count == span.First {
				terrainRanges[n-1].Count += span.Count
			} else {
				terrainRanges = append(terrainRanges, dx11.IndexRange{First: span.First, Count: span.Count})
			}
		}
		return terrainRanges
	}
	return &Scene3D{
		LightDir: V3{-1, -1, -1}, Ambient: 128.0 / 255,
		dx11MapBatch:       newDX11MapBatch(device),
		dx11PackedGeometry: device.CanCompactMap(),
		dx11EffectQueue:    queueEffects, dx11EffectFlush: flushEffects,
		dx11SceneClose: func() {
			if closeEffects != nil {
				closeEffects()
			}
			if closeCloth != nil {
				closeCloth()
			}
		},
		dx11ClothBatch: cloth,
		dx11CopyColor: func(region ScreenRegion, previous *Texture) (*Texture, error) {
			w, h := device.Size()
			x, y, width, height := region.Pixels(int32(w), int32(h))
			if width == 0 || height == 0 {
				return previous, nil
			}
			if previous == nil || previous.W != w || previous.H != h {
				previous.Delete()
				previous = &Texture{W: w, H: h, alternate: &dx11.Texture{}}
			}
			err := device.CopyColor(dx11Texture(previous), int(x), h-int(y+height), int(width), int(height))
			return previous, err
		},
		dx11NewWater: func(w, h int) (*WaterTarget, error) {
			target, err := device.NewTarget(w, h)
			if err != nil {
				return nil, err
			}
			return &WaterTarget{
				dx11Capture: target.CaptureScene, dx11Close: target.Close,
				nativeTexture: &Texture{W: w, H: h, alternate: target.Texture()},
				width:         int32(w), height: int32(h),
			}, nil
		},
		dx11NewShadow: func() (*ShadowMap, error) {
			target, err := device.NewTarget(256, 256)
			if err != nil {
				return nil, err
			}
			return &ShadowMap{
				dx11Capture: target.Capture, dx11Close: target.Close,
				silhouette: &Texture{W: 256, H: 256, alternate: target.Texture()},
			}, nil
		},
		dx11Capture: func(w, h int, draw func()) (*Texture, error) {
			texture, err := device.CaptureTexture(w, h, draw)
			if err != nil {
				return nil, err
			}
			return &Texture{W: w, H: h, alternate: texture}, nil
		},
		dx11Glow:     device.ApplyGlow,
		dx11Clear:    device.ClearColor,
		dx11Viewport: device.InViewport,
		dx11Mesh: func(vertices []Vertex, indices []uint32) (*Mesh, error) {
			streamed = fillDX11Vertices(streamed, vertices)
			native, err := device.StreamMesh(streamed, indices)
			if err != nil {
				return nil, err
			}
			mesh := &Mesh{Count: int32(len(indices)), alternate: native}
			mesh.updateBounds(vertices)
			return mesh, nil
		},
		dx11Terrain: func(mesh *Mesh, layer TerrainSplat, light, blocks *Texture, transform M4, state dx11SceneState, first bool, ranges []TerrainRange) error {
			native, ok := mesh.alternate.(*dx11.Mesh)
			if !ok {
				return fmt.Errorf("DX11 terrain requires a DX11 mesh")
			}
			calls, err := device.DrawTerrain(native, dx11Texture(layer.Tile), dx11Texture(layer.Mask),
				dx11Texture(light), dx11Texture(blocks), transform,
				dx11.TerrainStyle{Scene: nativeDX11Scene(state), TileSize: layer.TileSize, LayerBit: layer.LayerBit, Base: first}, compactRanges(ranges))
			if err != nil {
				return err
			}
			drawCalls += calls
			return nil
		},
		dx11TerrainOverlays: func(mesh *Mesh, layers []TerrainSplat, light, blocks *Texture, transform M4, state dx11SceneState, ranges []TerrainRange) (bool, error) {
			native, ok := mesh.alternate.(*dx11.Mesh)
			if !ok {
				return false, fmt.Errorf("DX11 terrain overlays require a DX11 mesh")
			}
			var packed [terrainOverlayLimit]dx11.TerrainLayer
			for i, layer := range layers {
				packed[i] = dx11.TerrainLayer{Tile: dx11Texture(layer.Tile), Mask: dx11Texture(layer.Mask), TileSize: layer.TileSize, LayerBit: layer.LayerBit}
			}
			calls, err := device.DrawTerrainOverlays(native, packed[:len(layers)], dx11Texture(light), dx11Texture(blocks), transform,
				nativeDX11Scene(state), compactRanges(ranges))
			drawCalls += calls
			return calls > 0, err
		},
		dx11Model: func(mesh *Mesh, texture *Texture, clipFromObject M4, style dx11ModelStyle) error {
			return drawDX11Mesh(device, mesh, texture, clipFromObject, style, instances[:])
		},
	}
}

var _ = dx11.ScreenVertex(spriteVertex{})

// NewDX11Sprites uses GX's existing UI geometry and ordered batching.
func NewDX11Sprites(maxQuads int, device *dx11.Device) *Sprites {
	var textureSlots [8]*dx11.Texture
	hover := dx11HoverReadback{device: device}
	return &Sprites{
		dx11Hover: hover.lookup, dx11QueueHover: hover.submit, dx11ResetHover: hover.reset,
		cap: maxQuads, nameDepth: -1, dx11DepthAt: device.DepthAt,
		dx11Draw: func(vertices []spriteVertex, texture, mask *Texture, slots []*Texture, options vulkan.SpriteOptions) error {
			native, ok := texture.alternate.(*dx11.Texture)
			if !ok {
				return fmt.Errorf("DX11 sprite batch requires a DX11 texture")
			}
			var nativeMask *dx11.Texture
			if mask != nil {
				nativeMask, ok = mask.alternate.(*dx11.Texture)
				if !ok {
					return fmt.Errorf("DX11 sprite mask requires a DX11 texture")
				}
			}
			stream := unsafe.Slice((*dx11.ScreenVertex)(unsafe.Pointer(unsafe.SliceData(vertices))), len(vertices))
			scale := options.PixelScale
			if scale <= 0 {
				scale = 1
			}
			for i, slot := range slots {
				textureSlots[i] = dx11Texture(slot)
			}
			return device.DrawScreenSprites(stream, options.Size, native, nativeMask, dx11.SpriteStyle{
				Textures: textureSlots[:len(slots)], Circle: [4]float32{options.Circle[0] * scale, options.Circle[1] * scale, options.Circle[2] * scale, scale},
				Portrait: options.MaskMode, NameDepth: options.NameDepth, Grayscale: options.Grayscale, Repeat: options.Repeat, Blend: uint8(options.Blend),
			})
		},
	}
}

func dx11Texture(texture *Texture) *dx11.Texture {
	if texture == nil {
		return nil
	}
	native, _ := texture.alternate.(*dx11.Texture)
	return native
}

func NewDX11SkinMesh(device *dx11.Device, vertices []SkinVertex, indices []uint32) (*SkinMesh, error) {
	mesh := &SkinMesh{vertexCount: len(vertices)}
	if len(vertices) == 0 || len(indices) == 0 {
		return mesh, nil
	}
	payload := make([]dx11.Vertex, len(vertices))
	for i, vertex := range vertices {
		bones, weights := vertex.Influences()
		payload[i] = dx11.Vertex{
			Position: [4]float32{vertex.Pos[0], vertex.Pos[1], vertex.Pos[2], 1},
			UV:       vertex.UV,
			Normal:   vertex.Normal,
			Color:    [4]float32{1, 1, 1, 1},
			Weights:  weights,
			Bones:    [3]uint32{uint32(bones[0]), uint32(bones[1]), uint32(bones[2])},
		}
	}
	native, err := device.UploadSkinMesh(payload, indices)
	if err != nil {
		return nil, err
	}
	mesh.alternate, mesh.Count = native, int32(len(indices))
	return mesh, nil
}

func NewDX11Skinner(device *dx11.Device) *Skinner {
	var palette [MaxBones][16]float32
	var boneCount uint32
	var crowdInstances [dx11.MaxInstances]dx11.Instance
	packed, closeAtlas := newDX11SkinBatches(device, crowdInstances[:])
	return &Skinner{
		uCrowdBase: -1,
		dx11Close:  closeAtlas,
		dx11Crowd: func(s *Scene3D, groups []SkinGroup, instances []SkinInstance, palettes *CrowdPalettes, ambient float32) (int, error) {
			written := len(palettes.Matrices) * 64
			if written > 0 {
				if err := device.SetCrowdPalette(skinPaletteMatrices(palettes.Matrices)); err != nil {
					return 0, err
				}
			}
			if packed != nil && !s.Shadow {
				return written, packed(s, groups, instances, ambient)
			}
			return written, drawDX11SkinGroups(device, s, groups, instances, ambient, crowdInstances[:])
		},
		dx11Palette: func(matrices []M4) error {
			boneCount = uint32(len(matrices))
			for i, matrix := range matrices {
				palette[i] = matrix
			}
			if boneCount == 0 {
				return nil
			}
			return device.SetSkinPalette(&palette)
		},
		dx11Draw: func(mesh *SkinMesh, texture *Texture, transform M4, state dx11SceneState, alphaRef, opacity float32, twoSided bool) error {
			native, ok := mesh.alternate.(*dx11.Mesh)
			if !ok {
				return fmt.Errorf("DX11 skin draw requires a DX11 mesh")
			}
			var shadowMode uint32
			if state.shadow {
				shadowMode = 1
			}
			if err := device.DrawMesh(native, dx11Texture(texture), transform, dx11.MeshStyle{
				ShadowMode: shadowMode,
				Scene:      nativeDX11Scene(state), Tint: [4]float32{1, 1, 1, opacity}, AlphaRef: alphaRef, Blend: opacity < 1, BoneCount: boneCount, CullBack: !twoSided,
			}); err != nil {
				return err
			}
			drawCalls++
			return nil
		},
	}
}

func nativeDX11Scene(s dx11SceneState) dx11.SceneStyle {
	return dx11.SceneStyle{
		World: s.world, ViewDepth: s.viewDepth, LightAmbient: s.lightAmbient,
		FogStartColor: s.fogStartColor, ClipPlane: s.clipPlane, FogEnd: s.fogEnd,
		CorpseFade: s.corpseFade, Lit: s.lit, ReplaceAlpha: s.replaceAlpha, ReverseDepth: s.reverseDepth,
	}
}

func drawDX11SkinGroups(device *dx11.Device, s *Scene3D, groups []SkinGroup, instances []SkinInstance, ambient float32, scratch []dx11.Instance) error {
	for _, group := range groups {
		mesh, ok := group.Mesh.alternate.(*dx11.Mesh)
		if !ok {
			return fmt.Errorf("DX11 crowd draw requires a DX11 skin mesh")
		}
		light := ambient
		if group.Unlit {
			light = 1
		}
		state := s.dx11State(Identity(), Identity(), light, true, true)
		state.replaceAlpha = true
		style := dx11.MeshStyle{
			CrowdSkin: true, Scene: nativeDX11Scene(state), Tint: [4]float32{1, 1, 1, 1},
			AlphaRef: group.AlphaRef, CullBack: !group.TwoSided,
		}
		for start, end := group.First, group.First+group.Count; start < end; {
			next := min(start+len(scratch), end)
			style.Instances = scratch[:next-start]
			for i, instance := range instances[start:next] {
				v := instance.View
				style.Instances[i] = dx11.Instance{
					Transform: instance.Projection, World: instance.World, Palette: instance.Palette,
					ViewDepth: [4]float32{v[2], v[6], v[10], v[14]}, Tint: [4]float32{1, 1, 1, 1},
				}
			}
			if err := device.DrawMesh(mesh, dx11Texture(group.Texture), Identity(), style); err != nil {
				return err
			}
			start = next
			drawCalls++
		}
	}
	return nil
}

func drawDX11ClothGroups(device *dx11.Device, s *Scene3D, groups []clothGroup, scratch []dx11.Instance) error {
	state := s.dx11State(Identity(), Identity(), s.Ambient, false, true)
	style := dx11.MeshStyle{
		ClothPose: true, Scene: nativeDX11Scene(state), Tint: [4]float32{1, 1, 1, 1}, AlphaRef: .5,
	}
	for _, group := range groups {
		mesh, ok := group.material.mesh.alternate.(*dx11.Mesh)
		if !ok {
			return fmt.Errorf("DX11 cloak draw requires a DX11 mesh")
		}
		texture := dx11Texture(group.material.texture)
		for start := 0; start < len(group.placements); {
			end := min(start+len(scratch), len(group.placements))
			style.Instances = scratch[:end-start]
			for i, placement := range group.placements[start:end] {
				view := placement.View
				style.Instances[i] = dx11.Instance{
					Transform: placement.Projection, World: placement.World, Palette: placement.Offsets,
					ViewDepth: [4]float32{view[2], view[6], view[10], view[14]}, Tint: [4]float32{1, 1, 1, 1},
				}
			}
			if err := device.DrawMesh(mesh, texture, Identity(), style); err != nil {
				return err
			}
			drawCalls++
			start = end
		}
	}
	return nil
}
