package render

import (
	"errors"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
	vk "github.com/bbredesen/go-vk"
)

// NewVulkanScene3D uses the canonical scene transforms with a Vulkan target.
func NewVulkanScene3D(frame *vulkan.Frame) *Scene3D {
	return &Scene3D{vulkanFrame: frame, vulkanMapPackingFrame: frame, LightDir: V3{-1, -1, -1}, Ambient: 128.0 / 255}
}

func (s *Scene3D) SetVulkanFrame(frame *vulkan.Frame, slot int) {
	s.vulkanFrame, s.vulkanMapPackingFrame, s.vulkanSlot = frame, frame, slot
}

func (s *Scene3D) UsesVulkan() bool { return s.vulkanFrame != nil }

func (s *Scene3D) drawVulkanInstances(m *Mesh, t *Texture, alphaRef float32, cullBack bool) {
	style := vulkanSceneStyle{lit: true, alphaRef: alphaRef, cullBack: cullBack}
	if s.Shadow {
		style.mode = 7
	}
	style.textures[0] = t
	s.queueVulkanInstances(m, s.vulkanInstances, style)
}

type vulkanSceneStyle struct {
	depthEqual                 bool
	projector                  M4
	waterFlags                 [4]int32
	waterViewport              [4]float32
	waterTime                  float32
	source, destination        vk.BlendFactor
	mode, terrainBit           uint32
	lit, terrainLight          bool
	alphaRef, tile, corpseFade float32
	blend                      vulkan.MeshBlend
	tint                       [4]float32
	uv                         [2]float32
	textures                   [8]*Texture
	cullBack, noDepthWrite     bool
}

func (s *Scene3D) drawVulkanModel(m *Mesh, t *Texture, world M4, alphaRef float32, blend, lit, cullBack bool) {
	style := vulkanSceneStyle{lit: lit, alphaRef: alphaRef, cullBack: cullBack}
	style.textures[0] = t
	if s.Shadow {
		style.mode, blend = 7, false
	}
	if blend {
		style.blend = vulkan.MeshAlpha
	}
	s.queueVulkan(m, world, style)
}

func (s *Scene3D) queueVulkan(m *Mesh, world M4, style vulkanSceneStyle) {
	s.queueVulkanRanges(m, world, style, nil)
}

func (s *Scene3D) queueVulkanRanges(m *Mesh, world M4, style vulkanSceneStyle, ranges []TerrainRange) {
	s.queueVulkanDraw(m, world, style, ranges, nil)
}

func (s *Scene3D) queueVulkanInstances(m *Mesh, worlds []M4, style vulkanSceneStyle) {
	if m == nil || m.Count == 0 || len(worlds) == 0 {
		return
	}
	if len(worlds) == 1 {
		s.queueVulkan(m, worlds[0], style)
		return
	}
	s.vulkanInstanceTransforms = s.vulkanInstanceTransforms[:0]
	for _, world := range worlds {
		mv := s.modelView(world)
		s.vulkanInstanceTransforms = append(s.vulkanInstanceTransforms, vulkan.MeshInstance{
			Model: world, ModelView: mv, ModelViewProjection: mv.Mul(s.projection),
		})
	}
	s.queueVulkanDraw(m, worlds[0], style, nil, s.vulkanInstanceTransforms)
}

func (s *Scene3D) queueVulkanDraw(m *Mesh, world M4, style vulkanSceneStyle, ranges []TerrainRange, instances []vulkan.MeshInstance) {
	if m == nil || m.Count == 0 {
		return
	}
	mv := s.modelView(world)
	uniforms := s.vulkanUniforms(world, mv, mv.Mul(s.projection), style, s.vulkanRaster.DepthTest)
	raster := s.vulkanDrawRaster(style)
	material, ok := s.vulkanMaterial(style.textures)
	if ok {
		if len(ranges) != 0 {
			drawCalls += s.vulkanFrame.AddMeshRanges(m.vulkan, uniforms, material, raster, ranges)
		} else if len(instances) != 0 {
			s.vulkanFrame.AddMeshInstances(m.vulkan, uniforms, material, raster, instances)
			drawCalls++
		} else {
			s.vulkanFrame.AddMesh(m.vulkan, uniforms, material, raster)
			drawCalls++
		}
	}
}

func (s *Scene3D) vulkanDrawRaster(style vulkanSceneStyle) vulkan.MeshRaster {
	raster := s.vulkanRaster
	raster.Blend = style.blend
	raster.Source, raster.Destination = style.source, style.destination
	raster.CullBack, raster.Clockwise = style.cullBack, style.cullBack
	raster.DepthWrite = raster.DepthWrite && !style.noDepthWrite
	raster.DepthEqual = style.depthEqual
	return raster
}

func (s *Scene3D) queueVulkanTinted(m *Mesh, vertices []Vertex, indices []uint32, worlds []M4, colors [][4]float32, style vulkanSceneStyle) {
	if len(worlds) == 0 {
		return
	}
	colored := len(worlds) > 1 && s.vulkanFrame.Device().SupportsInstanceColor()
	if m != nil && !colored {
		for i, world := range worlds {
			style.tint = colors[i]
			s.queueVulkan(m, world, style)
		}
		return
	}
	material, ok := s.vulkanMaterial(style.textures)
	if !ok {
		return
	}
	raster := s.vulkanDrawRaster(style)
	raster.InstanceColor = colored
	style.tint = colors[0]
	world := worlds[0]
	mv := s.modelView(world)
	uniforms := s.vulkanUniforms(world, mv, mv.Mul(s.projection), style, raster.DepthTest)
	if colored {
		s.vulkanInstanceTransforms = s.vulkanInstanceTransforms[:0]
		for i, world := range worlds {
			view := s.modelView(world)
			s.vulkanInstanceTransforms = append(s.vulkanInstanceTransforms, vulkan.MeshInstance{
				Model: world, ModelView: view, ModelViewProjection: view.Mul(s.projection), Color: colors[i],
			})
		}
	}
	if m != nil {
		s.vulkanFrame.AddMeshInstances(m.vulkan, uniforms, material, raster, s.vulkanInstanceTransforms)
	} else {
		data := unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), len(vertices)*vertexSize)
		if colored {
			s.vulkanFrame.AddStreamedMeshInstances(data, indices, uniforms, material, raster, s.vulkanInstanceTransforms)
		} else {
			s.vulkanFrame.AddStreamedMesh(data, indices, uniforms, material, raster)
		}
	}
	drawCalls++
}

func (s *Scene3D) queueVulkanTerrain(mesh *Mesh, layer TerrainSplat, light, layerBlocks *Texture, first bool, ranges []TerrainRange) {
	style := vulkanSceneStyle{mode: 1, tile: layer.TileSize, terrainLight: light != nil, alphaRef: -1}
	style.textures[0], style.textures[1], style.textures[2] = layer.Mask, layer.Tile, light
	if !first {
		style.blend, style.alphaRef = vulkan.MeshAlpha, 7.5/255
		if layerBlocks != nil {
			style.terrainBit, style.textures[7] = layer.LayerBit, layerBlocks
		}
	}
	s.queueVulkanRanges(mesh, Identity(), style, ranges)
}

func (s *Scene3D) drawVulkanTerrainOverlays(mesh *Mesh, layers []TerrainSplat, light, layerBlocks *Texture, ranges int) bool {
	frame := s.vulkanFrame
	if frame.Device().MapBatchLimit() == 0 {
		return false
	}
	style := vulkanSceneStyle{mode: 1, terrainLight: light != nil, alphaRef: 7.5 / 255, blend: vulkan.MeshAlpha}
	style.textures[2], style.textures[7] = light, layerBlocks
	// Terrain does not use the projector. Its four vectors store the
	// overlay's tile sizes and WLD layer bits without changing the UBO layout.
	var textures [2 * terrainOverlayLimit]vulkan.MapBatchTexture
	for i, layer := range layers {
		style.projector[i] = layer.TileSize
		if layerBlocks != nil {
			style.projector[8+i] = float32(layer.LayerBit)
		}
		material, ok := s.vulkanMaterial([8]*Texture{layer.Mask, layer.Tile})
		if !ok {
			return true
		}
		for slot := range 2 {
			textures[2*i+slot] = vulkan.MapBatchTexture{Image: material.Textures[slot], Repeat: material.Repeat[slot], NearestMip: material.NearestMip[slot]}
		}
	}
	world := Identity()
	view := s.modelView(world)
	uniforms := s.vulkanUniforms(world, view, view.Mul(s.projection), style, s.vulkanRaster.DepthTest)
	if material, ok := s.vulkanMaterial(style.textures); ok {
		drawCalls += frame.AddTerrainOverlays(mesh.vulkan, uniforms, material, s.vulkanDrawRaster(style),
			textures[:2*len(layers)], s.vulkanTerrainRanges[:ranges])
	}
	return true
}

func (s *Scene3D) vulkanUniforms(world, mv, mvp M4, style vulkanSceneStyle, clip bool) vulkan.SceneUniforms {
	uniforms := vulkan.SceneUniforms{
		Model: world, ModelViewProjection: mvp, ModelView: mv,
		LightAmbient:       [4]float32{s.LightDir[0], s.LightDir[1], s.LightDir[2], s.Ambient},
		Fog:                [4]float32{s.FogColor[0], s.FogColor[1], s.FogColor[2], 0},
		FogTileAlpha:       [4]float32{s.FogStart, s.FogEnd, style.tile, style.alphaRef},
		Tint:               style.tint,
		UVTimeFade:         [4]float32{style.uv[0], style.uv[1], style.waterTime, style.corpseFade},
		MaterialFlags:      [4]uint32{style.mode, 0, 0, style.terrainBit},
		WaterFlags:         style.waterFlags,
		ReflectionViewport: style.waterViewport,
		Projector:          style.projector,
	}
	if style.lit {
		uniforms.MaterialFlags[1] = 1
	}
	if style.terrainLight {
		uniforms.MaterialFlags[2] = 1
	}
	if clip {
		uniforms.ClipPlane = s.ClipPlane
	}
	return uniforms
}

func (s *Scene3D) vulkanMaterial(textures [8]*Texture) (vulkan.MeshMaterial, bool) {
	var material vulkan.MeshMaterial
	for i, texture := range textures {
		if texture == nil {
			continue
		}
		if texture.vulkan == nil {
			s.vulkanFrame.RecordError(errors.New("scene draw received a texture without Vulkan storage"))
			return material, false
		}
		material.Textures[i], material.Repeat[i] = texture.vulkan, texture.repeat
		material.NearestMip[i] = texture.vulkanWorld && !texture.vulkanBlendMips
	}
	return material, true
}

func (k *Skinner) drawVulkan(mesh *SkinMesh, texture *Texture, alphaRef float32, twoSided bool) {
	s := k.camera
	style := vulkanSceneStyle{mode: 10, alphaRef: alphaRef, corpseFade: k.nativeFade}
	style.tint[3] = k.opacity
	style.textures[0] = texture
	raster := vulkan.MeshRaster{
		DepthTest: true, DepthWrite: true, ReverseZ: s.ReverseDepth && !s.Shadow,
		CullBack: !twoSided, Clockwise: !twoSided,
	}
	if k.opacity < 1 {
		raster.Blend = vulkan.MeshAlpha
	} else if s.Shadow {
		style.mode = 7
	}
	uniforms := s.vulkanUniforms(k.uniformWorld, k.uniformView, k.uniformVP, style, true)
	uniforms.LightAmbient[3] = k.nativeAmbient
	if material, ok := s.vulkanMaterial(style.textures); ok {
		s.vulkanFrame.AddSkinned(mesh.vulkan, uniforms, material, raster, k.nativePalette)
		drawCalls++
	}
}

func (s *Scene3D) drawVulkanSkinCrowd(groups []SkinGroup, instances []SkinInstance, palettes *CrowdPalettes, ambient float32) int {
	matrices := skinPaletteMatrices(palettes.Matrices)
	base := s.vulkanFrame.AppendSkinPalettes(matrices)
	for _, group := range groups {
		s.drawVulkanSkinGroup(group, instances, base, ambient)
	}
	return len(matrices) * 64
}

func (s *Scene3D) skinGroupRaster(twoSided bool) vulkan.MeshRaster {
	return vulkan.MeshRaster{
		DepthTest: true, DepthWrite: true, ReverseZ: s.ReverseDepth && !s.Shadow,
		CullBack: !twoSided, Clockwise: !twoSided,
	}
}

func (s *Scene3D) drawVulkanSkinGroup(group SkinGroup, instances []SkinInstance, paletteBase int, ambient float32) {
	style := vulkanSceneStyle{mode: 10, alphaRef: group.AlphaRef}
	if s.Shadow {
		style.mode = 7
	}
	style.textures[0], style.tint[3] = group.Texture, 1
	uniforms := s.vulkanUniforms(M4{}, M4{}, M4{}, style, true)
	uniforms.LightAmbient[3] = ambient
	if group.Unlit {
		uniforms.LightAmbient[3] = 1
	}
	if material, ok := s.vulkanMaterial(style.textures); ok {
		s.vulkanFrame.AddSkinInstances(group.Mesh.vulkan, uniforms, material, s.skinGroupRaster(group.TwoSided),
			instances[group.First:group.First+group.Count], paletteBase)
		drawCalls++
	}
}

func (s *Scene3D) drawVulkanSkinBatches(geometry *vulkan.StreamedMapGeometry, groups []SkinGroup, instances []SkinInstance, palettes *CrowdPalettes, ambient float32) int {
	frame := s.vulkanFrame
	matrices := skinPaletteMatrices(palettes.Matrices)
	base := frame.AppendSkinPalettes(matrices)
	geometry.Crowd = true
	var page *vulkan.MapGeometry
	var scratch [vulkan.SkinBatchGroups]vulkan.SkinBatchDraw
	run := scratch[:0]
	limit := min(len(scratch), frame.Device().MapBatchLimit())
	var twoSided bool
	style := vulkanSceneStyle{mode: 10, tint: [4]float32{0, 0, 0, 1}}
	if s.Shadow {
		style.mode = 7
	}
	uniforms := s.vulkanUniforms(M4{}, M4{}, M4{}, style, true)
	uniforms.LightAmbient[3] = ambient
	flush := func() {
		if len(run) != 0 {
			frame.AddSkinBatch(page, run, uniforms, s.skinGroupRaster(twoSided), base)
			drawCalls++
			run = run[:0]
		}
	}
	appendGroup := func(group SkinGroup) {
		nextPage, placed, ok := s.vulkanMapPackingFrame.IncludeStreamedCrowdMesh(geometry, group.Mesh.vulkan, 48<<20, 16<<20, s.LimitCrowdUploads)
		if nextPage != page || twoSided != group.TwoSided || len(run) == limit {
			flush()
		}
		twoSided, page = group.TwoSided, nextPage
		if !ok {
			flush()
			s.drawVulkanSkinGroup(group, instances, base, ambient)
			return
		}
		material, ok := s.vulkanMaterial([8]*Texture{group.Texture})
		if !ok {
			return
		}
		run = append(run, vulkan.SkinBatchDraw{
			Range: placed, Instances: instances[group.First : group.First+group.Count],
			Texture:  vulkan.MapBatchTexture{Image: material.Textures[0], Repeat: material.Repeat[0], NearestMip: material.NearestMip[0]},
			AlphaRef: group.AlphaRef, Unlit: group.Unlit,
		})
	}
	if s.Shadow {
		// A silhouette retains the order of equal-depth alpha-tested parts.
		for _, group := range groups {
			appendGroup(group)
		}
	} else {
		for _, doubleSided := range []bool{false, true} {
			for _, group := range groups {
				if group.TwoSided == doubleSided {
					appendGroup(group)
				}
			}
		}
	}
	flush()
	return len(matrices) * 64
}

func vulkanEffectStyle(t *Texture, color [4]float32, src, dst uint32) vulkanSceneStyle {
	style := vulkanSceneStyle{
		mode: 3, tint: color, noDepthWrite: true, blend: vulkan.MeshCustomBlend,
		source: vulkanBlendFactor(src), destination: vulkanBlendFactor(dst),
	}
	style.textures[0] = t
	return style
}

func (s *Scene3D) drawVulkanEffect(m *Mesh, t *Texture, world M4, color [4]float32, src, dst uint32, clamp bool) {
	if s.queueVulkanPackedEffect(m, t, []M4{world}, [][4]float32{color}, src, dst, !clamp, nil) {
		return
	}
	previous := t.repeat
	t.repeat = !clamp
	s.queueVulkan(m, world, vulkanEffectStyle(t, color, src, dst))
	t.repeat = previous
}

func vulkanBlendFactor(factor uint32) vk.BlendFactor {
	switch factor {
	case gl.ONE:
		return vk.BLEND_FACTOR_ONE
	case gl.SRC_COLOR:
		return vk.BLEND_FACTOR_SRC_COLOR
	case gl.ONE_MINUS_SRC_COLOR:
		return vk.BLEND_FACTOR_ONE_MINUS_SRC_COLOR
	case gl.SRC_ALPHA:
		return vk.BLEND_FACTOR_SRC_ALPHA
	case gl.ONE_MINUS_SRC_ALPHA:
		return vk.BLEND_FACTOR_ONE_MINUS_SRC_ALPHA
	case gl.DST_ALPHA:
		return vk.BLEND_FACTOR_DST_ALPHA
	case gl.ONE_MINUS_DST_ALPHA:
		return vk.BLEND_FACTOR_ONE_MINUS_DST_ALPHA
	case gl.DST_COLOR:
		return vk.BLEND_FACTOR_DST_COLOR
	case gl.ONE_MINUS_DST_COLOR:
		return vk.BLEND_FACTOR_ONE_MINUS_DST_COLOR
	case gl.SRC_ALPHA_SATURATE:
		return vk.BLEND_FACTOR_SRC_ALPHA_SATURATE
	default:
		return vk.BLEND_FACTOR_ZERO
	}
}

// DrawStreamedTinted records a textured decal without writing scene depth.
func (s *Scene3D) DrawStreamedTinted(vertices []Vertex, indices []uint32, texture *Texture, tint [4]float32) {
	if texture == nil {
		return
	}
	if s.UsesDX11() {
		if s.dx11Error != nil || len(vertices) == 0 || len(indices) == 0 {
			return
		}
		mesh, err := s.dx11Mesh(vertices, indices)
		if err != nil {
			s.dx11Error = err
			return
		}
		defer mesh.Delete()
		s.DrawTinted(mesh, texture, Identity(), tint, true, false)
		return
	}
	style := vulkanSceneStyle{mode: 3, tint: tint, blend: vulkan.MeshAlpha, noDepthWrite: true}
	style.textures[0] = texture
	s.queueStreamedWorld(vertices, indices, Identity(), style, false)
}

// DrawStreamedCloth snapshots an already visible cloak into the vertex stream.
func (s *Scene3D) DrawStreamedCloth(vertices []Vertex, indices []uint32, texture *Texture, world M4, alphaRef, opacity float32) {
	if opacity < 1 && s.Shadow {
		return
	}
	style := vulkanSceneStyle{alphaRef: alphaRef}
	if s.Shadow {
		style.mode = 7
	} else if opacity < 1 {
		style.mode, style.blend = 9, vulkan.MeshAlpha // two-sided, like the opaque cape
		style.tint = [4]float32{1, 1, 1, opacity}
	}
	style.textures[0] = texture
	s.queueStreamedWorld(vertices, indices, world, style, true)
}

func (s *Scene3D) DrawStreamedClothOverlay(vertices []Vertex, indices []uint32, texture *Texture, world M4, tint [4]float32) {
	if s.Shadow {
		return
	}
	style := vulkanSceneStyle{mode: 3, tint: tint, blend: vulkan.MeshAlpha, noDepthWrite: true}
	style.textures[0] = texture
	s.drawStreamedClothOverlay(vertices, indices, world, style)
}

func (s *Scene3D) drawStreamedClothOverlay(vertices []Vertex, indices []uint32, world M4, style vulkanSceneStyle) {
	if s.ActiveOcclusion() != nil {
		var bounds Mesh
		bounds.updateBounds(vertices)
		if s.meshOccluded(&bounds, world) {
			return
		}
	}
	s.queueStreamedWorld(vertices, indices, world, style, false)
}

func (s *Scene3D) queueStreamedWorld(vertices []Vertex, indices []uint32, world M4, style vulkanSceneStyle, sharedTopology bool) {
	if len(vertices) == 0 || len(indices) == 0 {
		return
	}
	material, ok := s.vulkanMaterial(style.textures)
	if !ok {
		return
	}
	view := s.modelView(world)
	raster := s.vulkanDrawRaster(style)
	uniforms := s.vulkanUniforms(world, view, view.Mul(s.projection), style, raster.DepthTest)
	data := unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), len(vertices)*vertexSize)
	if sharedTopology {
		s.vulkanFrame.AddStreamedPose(data, indices, uniforms, material, raster)
	} else {
		s.vulkanFrame.AddStreamedMesh(data, indices, uniforms, material, raster)
	}
	drawCalls++
}
