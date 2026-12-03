package render

import (
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/shaders"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// Scene3D holds the shared 3D program and per-frame camera state.
type dx11SceneState struct {
	shadow                                            bool
	world                                             M4
	viewDepth, lightAmbient, fogStartColor, clipPlane [4]float32
	fogEnd, corpseFade                                float32
	lit, replaceAlpha, reverseDepth                   bool
}

type dx11Instance struct {
	transform, world M4
	viewDepth, tint  [4]float32
}

type dx11ModelStyle struct {
	waterBackground                 *Texture
	waterNormals                    [2]*Texture
	waterTime                       float32
	waterBelow                      bool
	reflection                      *Texture
	reflectionWeight                float32
	shadowMode                      uint32
	cullBack                        bool
	instances                       []dx11Instance
	scene                           dx11SceneState
	lit, replaceAlpha               bool
	effect                          bool
	effectSource, effectDestination int32
	effectRepeat                    bool
	tint                            [4]float32
	alphaRef                        float32
	blend, additive, noDepth        bool
	uvOffset                        [2]float32
	lightmap                        *Texture
	tileSize                        float32
}

type Scene3D struct {
	dx11CopyColor       func(ScreenRegion, *Texture) (*Texture, error)
	dx11NewWater        func(int, int) (*WaterTarget, error)
	dx11NewShadow       func() (*ShadowMap, error)
	dx11Capture         func(int, int, func()) (*Texture, error)
	dx11InstanceData    []dx11Instance
	dx11Viewport        func(int, int, int, int, func()) error
	dx11Clear           func([4]float32) error
	dx11Mesh            func([]Vertex, []uint32) (*Mesh, error)
	dx11Sky             bool
	dx11Instances       []M4
	dx11TerrainOverlays func(*Mesh, []TerrainSplat, *Texture, *Texture, M4, dx11SceneState, []TerrainRange) (bool, error)
	dx11Terrain         func(*Mesh, TerrainSplat, *Texture, *Texture, M4, dx11SceneState, bool, []TerrainRange) error
	dx11Ranges          []TerrainRange
	dx11PackedGeometry  bool
	dx11MapBatch        func(*Scene3D, *MapBatch, bool) error
	dx11ClothBatch      func(*Scene3D, [][4]float32, []clothGroup) error
	dx11Model           func(*Mesh, *Texture, M4, dx11ModelStyle) error
	dx11EffectQueue     func(*Scene3D, *Mesh, *Texture, []M4, [][4]float32, int32, int32, bool) bool
	dx11EffectFlush     func(*Scene3D)
	dx11SceneClose      func()
	dx11Error           error
	dx11Glow            func(int) error

	LimitCrowdUploads     bool
	coreEffectUploadBytes int

	HideMapEffects                                            bool
	TemporalJitter                                            [2]float32
	StaticObjectLOD                                           bool
	GeometryReduction                                         int // 0 high, 1 medium, 2 low
	ViewportW, ViewportH                                      int
	uniformWorld, uniformView, uniformVP                      M4
	worldUniformsValid                                        bool
	Occlusion                                                 *TerrainOcclusion
	occlusionWorlds                                           []M4
	occlusionColors                                           [][4]float32
	HideWeaponEffects                                         bool
	ReverseDepth                                              bool
	cameraView                                                M4
	cameraEye                                                 V3
	cameraValid                                               bool
	effectPoseAtlas, effectColorAtlas                         vertexTexels
	instanceBuffer                                            uint32
	instanceBytes                                             uint64
	instanceCount                                             int
	instanceData                                              []float32
	uInstanced                                                int32
	uClothBase                                                int32
	uInstanceColorOffset                                      int32
	uEffectPoseOffset                                         int32
	projection                                                M4 // current main/sky projection, combined before vertex transformation
	uTerrainLight                                             int32
	uTerrainLayerBit                                          int32
	Shadow                                                    bool // native black silhouette capture, preserving texture alpha
	effectStream                                              *Mesh
	effectPass                                                effectPassState
	effectQueue                                               effectQueue
	effectPipeline                                            effectPipeline
	mapPipeline                                               mapPipeline
	packedMapProgram, packedTranslucentMapProgram             packedMapShader
	prog                                                      uint32
	uWorld, uViewProj, uView, uLight, uAmb, uLit, uMode, uRef int32
	uFogColor, uFogRange, uTile, uTint, uUVOff                int32
	uClipPlane                                                int32
	uWaterReflection, uWaterViewport                          int32
	uWaterNormals, uWaterTime                                 int32
	uWaterBelow                                               int32
	terrainIndirect                                           uint32
	terrainIndirectBytes                                      uint64
	terrainCommands                                           []terrainCommand
	terrainCounts                                             []int32
	terrainOffsets                                            []uintptr
	terrainOverlay                                            terrainOverlay
	terrainHalo                                               terrainHalo
	View, Proj, SkyProj                                       M4
	LightDir                                                  V3
	Ambient                                                   float32
	CharacterAmbient                                          float32 // optional UI preview fill; zero keeps native character lighting
	FogColor                                                  V3
	FogStart, FogEnd                                          float32
	ClipPlane                                                 [4]float32 // world-space half-plane; zero disables clipping
	CullProjection                                            M4         // optional cropped reflection frustum
	WaterReflection                                           *WaterTarget
	WaterNormals                                              [2]*Texture
	WaterTime                                                 float32
	WaterBelow                                                bool
	waterBackground                                           *Texture
	waterBackgroundFBO, waterBackgroundFor                    uint32 // blit target when the scene is multisampled
	vulkanFrame, vulkanMapPackingFrame                        *vulkan.Frame
	vulkanSlot                                                int
	vulkanRaster                                              vulkan.MeshRaster
	vulkanInstances                                           []M4
	vulkanInstanceTransforms                                  []vulkan.MeshInstance
	vulkanTerrainRanges                                       []TerrainRange
	vulkanEffects                                             vulkanEffectBatch
}

func NewScene3D() (*Scene3D, error) {
	vertex := shaders.SceneVertex
	if sceneStorageSupported {
		vertex = strings.Replace(vertex, "#version 450 core\n", "#version 450 core\n#define SCENE_STORAGE\n", 1)
	} else if gl.Core33 && coreCrowdTexels != 0 {
		vertex = strings.Replace(vertex, "#version 450 core\n", "#version 450 core\n#define GX_GL33_CLOTH\n", 1)
	}
	p, err := Program("3D scene", vertex, shaders.SceneFragment)
	if err != nil {
		return nil, err
	}
	u := func(n string) int32 { return gl.GetUniformLocation(p, gl.Str(n+"\x00")) }
	if gl.Core33 && coreCrowdTexels != 0 {
		gl.ProgramUniform1i(p, u("clothPositionAtlas"), 11)
		gl.ProgramUniform1i(p, u("clothPlacementAtlas"), 12)
		gl.ProgramUniform1i(p, u("instanceColorAtlas"), 13)
		gl.ProgramUniform1i(p, u("effectKeyAtlas"), 14)
		gl.ProgramUniform1i(p, u("effectPoseAtlas"), 15)
	}
	return &Scene3D{prog: p, uClothBase: u("clothBase"), uInstanced: u("instanced"), uInstanceColorOffset: u("instanceColorOffset"), uEffectPoseOffset: u("effectPoseOffset"), uTerrainLight: u("hasTerrainLight"), uTerrainLayerBit: u("terrainLayerBit"), uWorld: u("world"), uViewProj: u("worldViewProj"), uView: u("worldView"), uLight: u("lightDir"),
		uAmb: u("ambient"), uLit: u("lit"), uMode: u("mode"), uRef: u("alphaRef"), uFogColor: u("fogColor"), uFogRange: u("fogRange"), uTile: u("tileSize"), uTint: u("tint"), uUVOff: u("uvOffset"), uClipPlane: u("clipPlane"), uWaterReflection: u("hasWaterReflection"), uWaterViewport: u("waterViewport"), uWaterNormals: u("hasWaterNormals"), uWaterTime: u("waterTime"), uWaterBelow: u("waterBelow"),
		LightDir: V3{-1, -1, -1}, Ambient: 128.0 / 255}, nil
}

// UsesOpenGL33 reports whether this scene uses the compatibility renderer.
func (s *Scene3D) UsesDX11() bool { return s != nil && s.dx11Model != nil }

func (s *Scene3D) UsesOpenGL33() bool { return s.dx11Model == nil && !s.UsesVulkan() && gl.Core33 }

// ResetCrowdUploads starts a new world frame's allowance for effect uploads.
func (s *Scene3D) ResetCrowdUploads() { s.coreEffectUploadBytes = 0 }

// Begin establishes D3D depth range and two-sided drawing. World meshes
// scope back-face culling only for proven coincident front/back surfaces.
func (s *Scene3D) Begin() {
	s.worldUniformsValid = false
	s.projection = s.depthProjection(s.Proj)
	if s.dx11Model != nil {
		return
	}
	if s.vulkanFrame != nil {
		s.vulkanRaster = vulkan.MeshRaster{DepthTest: true, DepthWrite: true, ReverseZ: s.ReverseDepth && !s.Shadow}
		return
	}
	if nativeClipDepth {
		gl.ClipControl(gl.LOWER_LEFT, gl.ZERO_TO_ONE)
	}
	gl.Enable(gl.DEPTH_TEST)
	s.applyDepthMode()
	gl.DepthMask(true)
	gl.Disable(gl.CULL_FACE)
	gl.UseProgram(s.prog)
	if s.ClipPlane != [4]float32{} {
		gl.Enable(gl.CLIP_DISTANCE0)
	} else {
		gl.Disable(gl.CLIP_DISTANCE0)
	}
	gl.Uniform4fv(s.uClipPlane, 1, &s.ClipPlane[0])
	gl.Uniform3f(s.uLight, s.LightDir[0], s.LightDir[1], s.LightDir[2])
	gl.Uniform1f(s.uAmb, s.Ambient)
	gl.Uniform3f(s.uFogColor, s.FogColor[0], s.FogColor[1], s.FogColor[2])
	gl.Uniform2f(s.uFogRange, s.FogStart, s.FogEnd)
}

// End restores the 2D state.
func (s *Scene3D) End() {
	if s.dx11Model != nil || s.vulkanFrame != nil {
		return
	}
	gl.Disable(gl.CLIP_DISTANCE0)
	gl.Disable(gl.DEPTH_TEST)
	gl.DepthMask(true)
	gl.Disable(gl.BLEND)
}

// DrawSolid draws a static coloured surface with the world's depth and fog.
func (s *Scene3D) DrawSolid(m *Mesh, tint [4]float32) {
	id := Identity()
	if s.UsesDX11() {
		s.submitDX11Model(m, nil, id, dx11ModelStyle{tint: tint, alphaRef: -1})
		return
	}
	if s.vulkanFrame != nil {
		s.queueVulkan(m, id, vulkanSceneStyle{mode: 5, alphaRef: -1, tint: tint})
		return
	}
	s.setWorld(id)
	gl.Uniform1i(s.uMode, 5)
	gl.Uniform1i(s.uLit, 0)
	gl.Uniform1f(s.uRef, -1)
	gl.Uniform4f(s.uTint, tint[0], tint[1], tint[2], tint[3])
	s.blend(false)
	m.Draw()
}

// DrawWater is the native WTR flipbook surface: tiled albedo * ARGB,
// alpha blending, fog and read-only scene depth.
func (s *Scene3D) DrawWater(m *Mesh, t *Texture, tileSize float32, tint [4]float32) {
	id := Identity()
	if s.UsesDX11() {
		style := dx11ModelStyle{tint: tint, alphaRef: -1, blend: true, tileSize: max(tileSize, 1)}
		if target := s.WaterReflection; target != nil && target.Ready() {
			style.reflection, style.reflectionWeight = target.nativeTexture, .1
			style.waterBackground = s.waterBackground
			style.waterNormals, style.waterTime, style.waterBelow = s.WaterNormals, s.WaterTime, s.WaterBelow
			if s.WaterBelow {
				style.reflectionWeight = .5
			}
		}
		s.submitDX11Model(m, t, id, style)
		return
	}
	if s.UsesVulkan() {
		style := vulkanSceneStyle{mode: 6, tile: tileSize, tint: tint, blend: vulkan.MeshAlpha, noDepthWrite: true}
		style.textures[0] = t
		if target := s.WaterReflection; target != nil && target.nativeTexture != nil {
			style.textures[3], style.waterFlags[0] = target.nativeTexture, 1
			w, h := s.vulkanFrame.Size()
			style.waterViewport = [4]float32{0, 0, float32(w), float32(h)}
			if s.WaterBelow {
				style.waterFlags[2] = 1
			}
			if (s.WaterBelow || s.waterBackground != nil) && s.WaterNormals[0] != nil && s.WaterNormals[1] != nil {
				style.textures[4] = s.waterBackground
				style.textures[5], style.textures[6] = s.WaterNormals[0], s.WaterNormals[1]
				style.waterTime, style.waterFlags[1] = s.WaterTime, 1
			}
		}
		s.queueVulkan(m, id, style)
		return
	}
	s.setWorld(id)
	gl.Uniform1i(s.uMode, 6)
	gl.Uniform1i(s.uLit, 0)
	gl.Uniform1f(s.uRef, 0)
	gl.Uniform1f(s.uTile, tileSize)
	gl.Uniform4f(s.uTint, tint[0], tint[1], tint[2], tint[3])
	if s.WaterReflection != nil && s.WaterReflection.color != 0 {
		var viewport [4]int32
		gl.GetIntegerv(gl.VIEWPORT, &viewport[0])
		gl.Uniform1i(s.uWaterReflection, 1)
		below := int32(0)
		if s.WaterBelow {
			below = 1
		}
		gl.Uniform1i(s.uWaterBelow, below)
		gl.Uniform4f(s.uWaterViewport, float32(viewport[0]), float32(viewport[1]), float32(viewport[2]), float32(viewport[3]))
		gl.BindTextureUnit(3, s.WaterReflection.color)
		if (s.WaterBelow || s.waterBackground != nil) && s.WaterNormals[0] != nil && s.WaterNormals[1] != nil {
			gl.Uniform1i(s.uWaterNormals, 1)
			gl.Uniform1f(s.uWaterTime, s.WaterTime)
			if !s.WaterBelow {
				gl.BindTextureUnit(4, s.waterBackground.ID)
			}
			gl.BindTextureUnit(5, s.WaterNormals[0].ID)
			gl.BindTextureUnit(6, s.WaterNormals[1].ID)
		} else {
			gl.Uniform1i(s.uWaterNormals, 0)
		}
	} else {
		gl.Uniform1i(s.uWaterReflection, 0)
	}
	gl.BindTextureUnit(0, t.ID)
	s.blend(true)
	gl.DepthMask(false)
	m.Draw()
	gl.DepthMask(true)
	gl.Disable(gl.BLEND)
}

// DrawModel draws a mesh with texture * clamped Gouraud diffuse.
func (s *Scene3D) DrawModel(m *Mesh, t *Texture, world M4, alphaRef float32, blend bool) {
	s.drawModel(m, t, world, alphaRef, blend, true)
}

// DrawEquipment uses the clockwise front faces of the native rigid item pass.
func (s *Scene3D) DrawEquipment(m *Mesh, t *Texture, world M4, alphaRef float32, blend bool) {
	if s.UsesDX11() {
		if !s.meshOccluded(m, world) {
			s.submitDX11Model(m, t, world, dx11ModelStyle{tint: [4]float32{1, 1, 1, 1}, alphaRef: alphaRef, blend: blend, lit: true, cullBack: true})
		}
		return
	}
	if s.vulkanFrame != nil {
		s.drawVulkanModel(m, t, world, alphaRef, blend, true, true)
		return
	}
	beginModelFaces(true)
	s.DrawModel(m, t, world, alphaRef, blend)
	endModelFaces(true)
}

func (s *Scene3D) drawModel(m *Mesh, t *Texture, world M4, alphaRef float32, blend, lit bool) {
	if s.meshOccluded(m, world) {
		return
	}
	s.drawVisibleModel(m, t, world, alphaRef, blend, lit)
}

func (s *Scene3D) drawVisibleModel(m *Mesh, t *Texture, world M4, alphaRef float32, blend, lit bool) {
	if s.dx11Model != nil {
		s.submitDX11Model(m, t, world, dx11ModelStyle{tint: [4]float32{1, 1, 1, 1}, alphaRef: alphaRef, blend: blend, lit: lit})
		return
	}
	if s.vulkanFrame != nil {
		s.drawVulkanModel(m, t, world, alphaRef, blend, lit, false)
		return
	}
	s.setWorld(world)
	gl.Uniform1i(s.uMode, 0)
	if s.Shadow {
		gl.Uniform1i(s.uMode, 7)
		blend = false
	}
	lighting := int32(0)
	if lit {
		lighting = 1
	}
	gl.Uniform1i(s.uLit, lighting)
	gl.Uniform1f(s.uRef, alphaRef)
	s.blend(blend)
	bindDiffuse(t)
	m.Draw()
}

// DrawTerrainLayer draws one layer pass: first opaque, later alpha-blended.
func (s *Scene3D) DrawTerrainLayer(m *Mesh, layer TerrainSplat, light, layerBlocks *Texture, first bool) {
	if s.dx11Terrain != nil {
		s.submitDX11Terrain(m, layer, light, layerBlocks, first, nil)
		return
	}
	if s.UsesVulkan() {
		s.queueVulkanTerrain(m, layer, light, layerBlocks, first, nil)
		return
	}
	s.terrainLayerState(layer, light, layerBlocks, first)
	m.Draw()
}

func (s *Scene3D) terrainLayerState(layer TerrainSplat, light, layerBlocks *Texture, first bool) {
	gl.Uniform1f(s.uTile, layer.TileSize)
	id := Identity()
	s.setWorld(id)
	gl.Uniform1i(s.uMode, 1)
	gl.Uniform1i(s.uLit, 0)
	if first {
		gl.Uniform1f(s.uRef, -1)
		s.blend(false)
	} else {
		gl.Uniform1f(s.uRef, 7.5/255)
		s.blend(true)
	}
	var layerBit uint32
	if !first && layerBlocks != nil {
		gl.BindTextureUnit(terrainLayerBlocksUnit, layerBlocks.ID)
		layerBit = layer.LayerBit
	}
	gl.Uniform1ui(s.uTerrainLayerBit, layerBit)
	gl.BindTextureUnit(0, layer.Mask.ID)
	gl.BindTextureUnit(1, layer.Tile.ID)
	gl.Uniform1i(s.uTerrainLight, 0)
	if light != nil {
		gl.BindTextureUnit(2, light.ID)
		gl.Uniform1i(s.uTerrainLight, 1)
	}
}

// DrawLightmap multiplies the frame by the terrain lightmap.
func (s *Scene3D) DrawLightmap(m *Mesh, lm *Texture) {
	id := Identity()
	if s.UsesVulkan() {
		style := vulkanSceneStyle{mode: 2, blend: vulkan.MeshMultiply}
		style.textures[0] = lm
		s.queueVulkan(m, id, style)
		return
	}
	s.setWorld(id)
	gl.Uniform1i(s.uMode, 2)
	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.DST_COLOR, gl.ZERO)
	gl.BindTextureUnit(0, lm.ID)
	m.Draw()
	gl.Disable(gl.BLEND)
}

func (s *Scene3D) blend(on bool) {
	if on {
		gl.Enable(gl.BLEND)
		gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
	} else {
		gl.Disable(gl.BLEND)
	}
}

// SetWrap sets a texture's addressing (terrain tiles repeat).
func (t *Texture) SetWrap(repeat bool) {
	if t == nil {
		return
	}
	t.repeat = repeat
	if t.alternate != nil || t.vulkan != nil {
		return
	}
	mode := int32(gl.CLAMP_TO_EDGE)
	if repeat {
		mode = gl.REPEAT
	}
	gl.TextureParameteri(t.ID, gl.TEXTURE_WRAP_S, mode)
	gl.TextureParameteri(t.ID, gl.TEXTURE_WRAP_T, mode)
}

// BeginSky switches to the sky projection (near 10, far 100000) without
// depth; EndSky restores the scene projection and depth.
func (s *Scene3D) BeginSky() {
	s.projection = s.depthProjection(s.SkyProj)
	if s.UsesDX11() {
		s.dx11Sky = true
		return
	}
	if s.vulkanFrame != nil {
		s.vulkanRaster.DepthTest, s.vulkanRaster.DepthWrite = false, false
		return
	}
	gl.Disable(gl.CLIP_DISTANCE0)
	gl.Disable(gl.DEPTH_TEST)
	gl.DepthMask(false)
}

func (s *Scene3D) EndSky() {
	s.projection = s.depthProjection(s.Proj)
	if s.UsesDX11() {
		s.dx11Sky = false
		return
	}
	if s.vulkanFrame != nil {
		s.vulkanRaster.DepthTest, s.vulkanRaster.DepthWrite = true, true
		return
	}
	if s.ClipPlane != [4]float32{} {
		gl.Enable(gl.CLIP_DISTANCE0)
	}
	gl.Enable(gl.DEPTH_TEST)
	gl.DepthMask(true)
	gl.Disable(gl.BLEND)
}

// DrawUnlit draws texture * (1,1,1,alpha) with alpha blending.
func (s *Scene3D) DrawUnlit(m *Mesh, t *Texture, world M4, alpha float32, uvOff [2]float32) {
	s.DrawUnlitTint(m, t, world, [4]float32{1, 1, 1, alpha}, uvOff)
}

func (s *Scene3D) DrawUnlitTint(m *Mesh, t *Texture, world M4, tint [4]float32, uvOff [2]float32) {
	if s.UsesDX11() {
		s.submitDX11Model(m, t, world, dx11ModelStyle{tint: tint, alphaRef: -1, blend: true, uvOffset: uvOff})
		return
	}
	if s.vulkanFrame != nil {
		style := vulkanSceneStyle{mode: 3, blend: vulkan.MeshAlpha, tint: tint, uv: uvOff}
		style.textures[0] = t
		s.queueVulkan(m, world, style)
		return
	}
	s.setWorld(world)
	gl.Uniform1i(s.uMode, 3)
	gl.Uniform4f(s.uTint, tint[0], tint[1], tint[2], tint[3])
	gl.Uniform2f(s.uUVOff, uvOff[0], uvOff[1])
	s.blend(true)
	bindDiffuse(t)
	m.Draw()
}

// DrawLightmapped draws DG geometry: texture * lightmap (clamp), unlit.
func (s *Scene3D) DrawLightmapped(m *Mesh, t, lm *Texture) {
	s.drawLightmapped(m, t, lm, false)
}

func (s *Scene3D) drawLightmapped(m *Mesh, t, lm *Texture, visible bool) {
	if !visible && s.meshOccluded(m, Identity()) {
		return
	}
	id := Identity()
	if s.UsesDX11() {
		s.submitDX11Model(m, t, id, dx11ModelStyle{tint: [4]float32{1, 1, 1, 1}, alphaRef: NativeWorldAlphaRef(true), lightmap: lm})
		return
	}
	if s.vulkanFrame != nil {
		style := vulkanSceneStyle{mode: 4, alphaRef: NativeWorldAlphaRef(true)}
		style.textures[0], style.textures[1] = t, lm
		s.queueVulkan(m, id, style)
		return
	}
	s.setWorld(id)
	gl.Uniform1i(s.uMode, 4)
	gl.Uniform1f(s.uRef, NativeWorldAlphaRef(true))
	s.blend(false)
	bindDiffuse(t)
	gl.BindTextureUnit(1, lm.ID)
	m.Draw()
}

// DrawTinted draws texture*tint unlit. blend: alpha blending; additive:
// SRCALPHA/ONE. Blended draws do not write depth.
func (s *Scene3D) DrawTinted(m *Mesh, t *Texture, world M4, tint [4]float32, blend, additive bool) {
	if t == nil {
		return
	}
	if s.UsesDX11() {
		s.submitDX11Model(m, t, world, dx11ModelStyle{tint: tint, alphaRef: -1, blend: blend, additive: additive})
		return
	}
	if s.vulkanFrame != nil {
		style := vulkanSceneStyle{mode: 3, tint: tint, noDepthWrite: blend}
		style.textures[0] = t
		if blend {
			style.blend = vulkan.MeshAlpha
			if additive {
				style.blend = vulkan.MeshAdditive
			}
		}
		s.queueVulkan(m, world, style)
		return
	}
	s.setWorld(world)
	gl.Uniform1i(s.uMode, 3)
	gl.Uniform4f(s.uTint, tint[0], tint[1], tint[2], tint[3])
	gl.Uniform2f(s.uUVOff, 0, 0)
	if blend {
		gl.Enable(gl.BLEND)
		if additive {
			gl.BlendFunc(gl.SRC_ALPHA, gl.ONE)
		} else {
			gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
		}
		gl.DepthMask(false)
	} else {
		gl.Disable(gl.BLEND)
	}
	gl.BindTextureUnit(0, t.ID)
	m.Draw()
	gl.DepthMask(true)
	gl.Disable(gl.BLEND)
}

// Combine model and camera transforms before the shader adds small local
// positions. This avoids float cancellation at map coordinates, as Godot's
// MODELVIEW_MATRIX, while retaining the native LH camera and projection.
func (s *Scene3D) setWorld(world M4) {
	gl.Uniform1i(s.uInstanced, 0)
	mv := s.modelView(world)
	mvp := mv.Mul(s.projection)
	if s.worldUniformsValid && s.uniformWorld == world && s.uniformView == mv && s.uniformVP == mvp {
		return
	}
	s.uniformWorld, s.uniformView, s.uniformVP = world, mv, mvp
	s.worldUniformsValid = true
	gl.UniformMatrix4fv(s.uWorld, 1, false, &s.uniformWorld[0])
	gl.UniformMatrix4fv(s.uView, 1, false, &s.uniformView[0])
	gl.UniformMatrix4fv(s.uViewProj, 1, false, &s.uniformVP[0])
}

// SetCameraView retains the eye independently of the rounded view translation.
func (s *Scene3D) SetCameraView(eye, target, up V3) {
	s.View = LookAtLH(eye, target, up)
	s.cameraView, s.cameraEye, s.cameraValid = s.View, eye, true
}

func (s *Scene3D) modelView(world M4) M4 {
	mv := world.Mul(s.View)
	if s.cameraValid && s.View == s.cameraView {
		t := cameraRelativeTranslation(world, s.View, s.cameraEye)
		mv[12], mv[13], mv[14] = t[0], t[1], t[2]
	}
	return mv
}

func cameraRelativeTranslation(world, view M4, eye V3) (t V3) {
	// Subtract large positions before rotating, instead of cancelling two
	// separately rounded world-space dot products.
	x := float64(world[12]) - float64(eye[0])
	y := float64(world[13]) - float64(eye[1])
	z := float64(world[14]) - float64(eye[2])
	for j := range t {
		t[j] = float32(x*float64(view[j]) + y*float64(view[4+j]) + z*float64(view[8+j]))
	}
	return t
}

// Keep CPU projection/frustum coordinates native; invert only the GPU depth.
func (s *Scene3D) depthProjection(p M4) M4 {
	if !s.Shadow && s.ClipPlane == [4]float32{} {
		p = jitterProjection(p, s.TemporalJitter)
	}
	if s.ReverseDepth && !s.Shadow {
		for i := 0; i < 4; i++ {
			p[i*4+2] = p[i*4+3] - p[i*4+2]
		}
	}
	return p
}

func (s *Scene3D) applyDepthMode() {
	if s.ReverseDepth && !s.Shadow {
		gl.DepthFunc(gl.GEQUAL)
		gl.ClearDepth(0)
	} else {
		gl.DepthFunc(gl.LEQUAL)
		gl.ClearDepth(1)
	}
}

// SetReverseDepth scopes depth state without rebinding the drawing program.
func (s *Scene3D) SetReverseDepth(enabled bool) {
	s.ReverseDepth = enabled
	if s.UsesDX11() {
		return
	}
	if s.vulkanFrame != nil {
		s.vulkanRaster.ReverseZ = enabled && !s.Shadow
	} else {
		s.applyDepthMode()
	}
}

// DrawModelFaded keeps cutout testing on the source texture and applies
// concealment afterward, matching the character skin alpha.
func (s *Scene3D) DrawModelFaded(m *Mesh, t *Texture, world M4, alphaRef, opacity float32) {
	s.drawModelFaded(m, t, world, alphaRef, opacity, true)
}
func (s *Scene3D) drawModelFaded(m *Mesh, t *Texture, world M4, alphaRef, opacity float32, lit bool) {
	if s.Shadow || s.meshOccluded(m, world) {
		return
	}
	if s.UsesDX11() {
		s.submitDX11Model(m, t, world, dx11ModelStyle{tint: [4]float32{1, 1, 1, opacity}, alphaRef: alphaRef, blend: true, lit: lit, replaceAlpha: true, cullBack: lit}) // unlit cloth is two-sided
		return
	}
	if s.UsesVulkan() {
		style := vulkanSceneStyle{
			mode: 9, lit: lit, alphaRef: alphaRef, tint: [4]float32{1, 1, 1, opacity},
			blend: vulkan.MeshAlpha, cullBack: lit,
		}
		style.textures[0] = t
		s.queueVulkan(m, world, style)
		return
	}
	s.setWorld(world)
	gl.Uniform1i(s.uMode, 9)
	lighting := int32(0)
	if lit {
		lighting = 1
	}
	gl.Uniform1i(s.uLit, lighting)
	gl.Uniform1f(s.uRef, alphaRef)
	gl.Uniform4f(s.uTint, 1, 1, 1, opacity)
	s.blend(true)
	if lit {
		gl.Enable(gl.CULL_FACE)
		gl.FrontFace(gl.CW)
		gl.CullFace(gl.BACK)
	} else {
		gl.Disable(gl.CULL_FACE)
	}
	gl.DepthMask(true)
	bindDiffuse(t)
	m.Draw()
	gl.Disable(gl.CULL_FACE)
	gl.FrontFace(gl.CCW)
	gl.Disable(gl.BLEND)
}

// DrawClothOverlay draws a decal that follows a cloak: the texture times an
// RGBA tint, alpha blended over the cloth, without writing depth.
func (s *Scene3D) DrawClothOverlay(m *Mesh, t *Texture, world M4, tint [4]float32) {
	if s.Shadow || s.meshOccluded(m, world) {
		return
	}
	if s.UsesDX11() {
		s.DrawUnlitTint(m, t, world, tint, [2]float32{})
		return
	}
	if s.UsesVulkan() {
		style := vulkanSceneStyle{mode: 3, blend: vulkan.MeshAlpha, tint: tint, noDepthWrite: true}
		style.textures[0] = t
		s.queueVulkan(m, world, style)
		return
	}
	gl.Disable(gl.CULL_FACE)
	gl.DepthMask(false)
	s.DrawUnlitTint(m, t, world, tint, [2]float32{})
	gl.DepthMask(true)
}

// DrawCloth uses a constant diffuse term, like the unlit cloak shoulder pass.
// Cutout, concealment and shadow behavior are shared with ordinary models.
func (s *Scene3D) DrawCloth(m *Mesh, t *Texture, world M4, alphaRef, opacity float32) {
	if opacity < 1 {
		s.drawModelFaded(m, t, world, alphaRef, opacity, false)
	} else {
		s.drawModel(m, t, world, alphaRef, false, false)
	}
}

func (s *Scene3D) DX11Error() error { return s.dx11Error }

// ApplyDX11Glow composites the world before drawing the interface.
func (s *Scene3D) ApplyDX11Glow(level int) {
	if s.dx11Error == nil && s.dx11Glow != nil && level > 0 {
		s.dx11Error = s.dx11Glow(level)
		if s.dx11Error == nil {
			drawCalls += 3
		}
	}
}

func (s *Scene3D) submitDX11Model(mesh *Mesh, texture *Texture, world M4, style dx11ModelStyle) {
	if s.dx11Error == nil {
		style.noDepth = s.dx11Sky
		if s.Shadow {
			style.shadowMode, style.blend = 1, false
		}
		view := s.modelView(world)
		style.scene = s.dx11State(world, view, s.Ambient, style.lit, !style.effect && (style.lit || style.alphaRef >= 0 || style.shadowMode == 2 || style.tileSize > 0 || texture == nil))
		style.scene.replaceAlpha = style.replaceAlpha
		s.dx11Error = s.dx11Model(mesh, texture, view.Mul(s.projection), style)
	}
}

func (s *Scene3D) dx11State(world, view M4, ambient float32, lit, fog bool) dx11SceneState {
	direction := s.LightDir.Norm().Scale(-1)
	state := dx11SceneState{
		world: world, viewDepth: [4]float32{view[2], view[6], view[10], view[14]},
		lightAmbient: [4]float32{direction[0], direction[1], direction[2], ambient},
		lit:          lit, reverseDepth: s.ReverseDepth && !s.Shadow,
	}
	if !s.dx11Sky {
		state.clipPlane = s.ClipPlane
		if fog {
			state.fogStartColor = [4]float32{s.FogColor[0], s.FogColor[1], s.FogColor[2], s.FogStart}
			state.fogEnd = s.FogEnd
		}
	}
	return state
}

func (s *Scene3D) submitDX11Instances(mesh *Mesh, texture *Texture, worlds []M4, colors [][4]float32, style dx11ModelStyle) {
	if len(worlds) == 0 || s.dx11Error != nil || mesh == nil || mesh.Count == 0 {
		return
	}
	if len(worlds) == 1 {
		if len(colors) != 0 {
			style.tint = colors[0]
		}
		s.submitDX11Model(mesh, texture, worlds[0], style)
		return
	}
	s.dx11InstanceData = s.dx11InstanceData[:0]
	for i, world := range worlds {
		view := s.modelView(world)
		tint := [4]float32{1, 1, 1, 1}
		if len(colors) != 0 {
			tint = colors[i]
		}
		s.dx11InstanceData = append(s.dx11InstanceData, dx11Instance{
			transform: view.Mul(s.projection), world: world,
			viewDepth: [4]float32{view[2], view[6], view[10], view[14]}, tint: tint,
		})
	}
	style.instances = s.dx11InstanceData
	s.submitDX11Model(mesh, texture, Identity(), style)
}
