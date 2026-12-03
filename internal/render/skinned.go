package render

import (
	"log"
	"strings"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/shaders"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// SkinVertex is the GPU layout of a skinned vertex. Legacy meshes use two
// influences, with the third weight set to zero.
type SkinVertex struct {
	Pos, Normal                       V3
	UV                                [2]float32
	Weight, SecondWeight, ThirdWeight float32
	Bone0, Bone1, Bone2               uint8
}

func (v SkinVertex) Influences() (bones [3]int, weights [3]float32) {
	return [3]int{int(v.Bone0), int(v.Bone1), int(v.Bone2)},
		[3]float32{v.Weight, v.SecondWeight, v.ThirdWeight}
}

// StealthOpacity gives concealment its subtle fade while preserving original colors.
// Native texture factor replaces the authored texture alpha; multiplying
// that alpha made otherwise opaque clothing disappear.
const StealthOpacity float32 = .65

// GhostOpacity is the spirit of a dead player: Game.exe 0x414fb0 draws state-2
// characters with texture factor 0x64FFFFFF, an alpha of 100/255.
const GhostOpacity float32 = 100.0 / 255

const MaxBones = 256 // EP5 bone indices occupy one byte.
const skinVertexStride = int(unsafe.Sizeof(SkinVertex{}))

// SkinMesh is a skinned triangle list.
type SkinMesh struct {
	alternate     interface{ Close() }
	vulkan        *vulkan.Mesh
	vao, vbo, ebo uint32
	Count         int32
	vertexCount   int
	indexType     uint32
	bytes         uint64
}

func NewVulkanSkinMesh(d *vulkan.Device, vertices []SkinVertex, indices []uint32) (*SkinMesh, error) {
	mesh := &SkinMesh{vertexCount: len(vertices)}
	if len(vertices) == 0 || len(indices) == 0 {
		return mesh, nil
	}
	data := unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), len(vertices)*skinVertexStride)
	native, err := d.NewSkinMesh(data, indices)
	if err != nil {
		return nil, err
	}
	mesh.Count, mesh.vulkan = int32(len(indices)), native
	return mesh, nil
}

func NewSkinMesh(v []SkinVertex, idx []uint32) *SkinMesh {
	m := &SkinMesh{Count: int32(len(idx)), vertexCount: len(v)}
	if len(v) == 0 || len(idx) == 0 {
		return m
	}
	gl.CreateBuffers(1, &m.vbo)
	gl.NamedBufferStorage(m.vbo, len(v)*skinVertexStride, unsafe.Pointer(&v[0]), 0)
	gl.CreateBuffers(1, &m.ebo)
	var indexBytes uintptr
	m.indexType, indexBytes = uploadMeshIndices(m.ebo, idx)
	m.bytes = uint64(len(v)*skinVertexStride + len(idx)*int(indexBytes))
	addGPUBytes(m.bytes)
	gl.CreateVertexArrays(1, &m.vao)
	bindSkinMeshLayout(m.vao, m.vbo, m.ebo)
	return m
}

func bindSkinMeshLayout(vao, vbo, ebo uint32) {
	gl.VertexArrayVertexBuffer(vao, 0, vbo, 0, int32(skinVertexStride))
	gl.VertexArrayElementBuffer(vao, ebo)
	for i, a := range []struct {
		n   int32
		off uint32
	}{{3, 0}, {3, 12}, {2, 24}, {3, 32}} {
		gl.EnableVertexArrayAttrib(vao, uint32(i))
		gl.VertexArrayAttribFormat(vao, uint32(i), a.n, gl.FLOAT, false, a.off)
		gl.VertexArrayAttribBinding(vao, uint32(i), 0)
	}
	gl.EnableVertexArrayAttrib(vao, 4)
	gl.VertexArrayAttribIFormat(vao, 4, 3, gl.UNSIGNED_BYTE, 44)
	gl.VertexArrayAttribBinding(vao, 4, 0)
}

func (m *SkinMesh) Delete() {
	if m == nil {
		return
	}
	if m.alternate != nil {
		m.alternate.Close()
		*m = SkinMesh{}
		return
	}
	if m.vulkan != nil {
		m.vulkan.Close()
		*m = SkinMesh{}
		return
	}
	if m.vao == 0 {
		return
	}
	gl.DeleteVertexArrays(1, &m.vao)
	gl.DeleteBuffers(1, &m.vbo)
	gl.DeleteBuffers(1, &m.ebo)
	removeGPUBytes(m.bytes)
	*m = SkinMesh{}
}

// Skinner draws skinned meshes with the shared fragment stage.
type Skinner struct {
	dx11Close   func()
	dx11Crowd   func(*Scene3D, []SkinGroup, []SkinInstance, *CrowdPalettes, float32) (int, error)
	dx11Palette func([]M4) error
	dx11Draw    func(*SkinMesh, *Texture, M4, dx11SceneState, float32, float32, bool) error

	native                                             bool
	nativeAmbient, nativeFade                          float32
	nativePalette                                      int
	uniformWorld, uniformView, uniformVP               M4
	camera                                             *Scene3D
	view, projection                                   M4
	palette                                            uint32
	prog                                               uint32
	uBoneCount, uWorld, uViewProj, uView, uLight, uAmb int32
	uMode, uRef, uFogColor, uFogRange                  int32
	uClipPlane                                         int32
	uOpacity                                           int32
	uCorpseFade                                        int32
	opacity                                            float32
	uCrowdBase                                         int32
	crowdAtlas                                         vertexTexels
	crowdBuffers                                       [2]uint32 // instance and material buffers
	crowdBytes                                         [2]uint64
	indirect                                           *Skinner
	boundCrowdTextures                                 bool
	uCrowdDrawOffset                                   int32
}

func NewSkinner() (*Skinner, error) {
	vertex := shaders.SkinVertex
	name := "skinned meshes"
	if skinCrowdSupported {
		define := "SKIN_CROWD"
		if gl.Core33 {
			define = "GX_GL33_CROWD"
		}
		vertex = strings.Replace(vertex, "#version 450 core\n", "#version 450 core\n#define "+define+"\n", 1)
		name = "skinned instancing"
	}
	p, err := Program(name, vertex, shaders.SceneFragment)
	if err != nil {
		return nil, err
	}
	var palette uint32
	gl.CreateBuffers(1, &palette)
	gl.NamedBufferStorage(palette, MaxBones*64, nil, gl.DYNAMIC_STORAGE_BIT)
	addGPUBytes(MaxBones * 64)
	k := skinProgram(p, palette)
	if gl.Core33 && skinCrowdSupported {
		gl.ProgramUniform1i(p, gl.GetUniformLocation(p, gl.Str("crowdInstances\x00")), 9)
		gl.ProgramUniform1i(p, gl.GetUniformLocation(p, gl.Str("crowdPalette\x00")), 10)
	}
	if skinMultidrawSupported {
		vertex := strings.Replace(vertex, "#version 450 core\n", "#version 450 core\n#extension GL_ARB_shader_draw_parameters : require\n#define SKIN_INDIRECT\n", 1)
		if skinIndirectSupported {
			fragment := strings.Replace(shaders.SceneFragment, "#version 450 core\n", "#version 450 core\n#extension GL_ARB_bindless_texture : require\n#define SKIN_INDIRECT\n", 1)
			indirect, err := Program("skinned bindless indirect", vertex, fragment)
			if err != nil {
				log.Printf("skinned bindless shader: %v", err)
			} else {
				k.indirect = skinProgram(indirect, palette)
			}
		}
		if k.indirect == nil {
			fragment := strings.Replace(shaders.SceneFragment, "#version 450 core\n", "#version 450 core\n#define SKIN_INDIRECT\n#define SKIN_BOUND\n", 1)
			indirect, err := Program("skinned bound indirect", vertex, fragment)
			if err != nil {
				log.Printf("skinned bound shader: %v", err)
			} else {
				k.indirect = skinProgram(indirect, palette)
				k.indirect.boundCrowdTextures = true
				log.Printf("OpenGL crowd draw path: indirect with bound textures")
			}
		}
	}
	return k, nil
}

func NewVulkanSkinner() *Skinner {
	return &Skinner{native: true, uCrowdBase: -1}
}

// CrowdInstancing reports whether this program can read batched poses.
func (k *Skinner) CrowdInstancing() bool { return k.dx11Crowd != nil || k.native || k.uCrowdBase >= 0 }

func skinProgram(p, palette uint32) *Skinner {
	u := func(n string) int32 { return gl.GetUniformLocation(p, gl.Str(n+"\x00")) }
	return &Skinner{prog: p, uCrowdBase: u("crowdBase"), uCrowdDrawOffset: u("drawOffset"), palette: palette, uBoneCount: u("boneCount"), uWorld: u("world"), uViewProj: u("worldViewProj"), uView: u("worldView"),
		uLight: u("lightDir"), uAmb: u("ambient"), uMode: u("mode"), uRef: u("alphaRef"),
		uFogColor: u("fogColor"), uFogRange: u("fogRange"), uClipPlane: u("clipPlane"), uOpacity: u("actorOpacity"), uCorpseFade: u("corpseFade")}
}

// Begin binds the program with the scene's camera, light and fog.
func (k *Skinner) Begin(s *Scene3D, ambient float32) {
	if k.dx11Draw != nil || k.native {
		k.camera = s
		k.view, k.projection = s.View, s.depthProjection(s.Proj)
		k.nativeAmbient, k.opacity, k.nativeFade, k.nativePalette = ambient, 1, 0, 0
		return
	}
	// A creature can follow UI previews, shadows or transparent emitters.
	// Establish its own depth contract instead of inheriting the previous pass.
	gl.Enable(gl.DEPTH_TEST)
	s.applyDepthMode()
	gl.DepthMask(true)
	gl.Disable(gl.BLEND)
	gl.Disable(gl.CULL_FACE)
	gl.Disable(gl.POLYGON_OFFSET_FILL)
	gl.UseProgram(k.prog)
	k.SetOpacity(1)
	k.SetCorpseFade(0)
	gl.BindBufferBase(gl.UNIFORM_BUFFER, 0, k.palette)
	gl.Uniform4fv(k.uClipPlane, 1, &s.ClipPlane[0])
	k.view, k.projection = s.View, s.depthProjection(s.Proj)
	k.camera = s
	gl.Uniform3f(k.uLight, s.LightDir[0], s.LightDir[1], s.LightDir[2])
	gl.Uniform1f(k.uAmb, ambient)
	gl.Uniform3f(k.uFogColor, s.FogColor[0], s.FogColor[1], s.FogColor[2])
	gl.Uniform2f(k.uFogRange, s.FogStart, s.FogEnd)
	// Native skin uses material/actor opacity, not DDS alpha, after the
	// alpha-test decision. Low-alpha shoulder textures must still write an
	// opaque surface into offscreen world and portrait buffers.
	gl.Uniform1i(k.uMode, 10)
	if s.Shadow {
		gl.Uniform1i(k.uMode, 7)
	}
}

// SetPose uploads the per-bone skin matrices (B*F, row-vector).
func (k *Skinner) SetPose(world M4, bones []M4) {
	k.SetWorld(world)
	k.SetPalette(bones)
}

// SetWorld sets the transforms shared by all parts of an actor.
func (k *Skinner) SetWorld(world M4) {
	mv := k.camera.modelView(world)
	mvp := mv.Mul(k.projection)
	k.uniformWorld, k.uniformView, k.uniformVP = world, mv, mvp
	if k.dx11Draw != nil || k.native {
		return
	}
	gl.UniformMatrix4fv(k.uWorld, 1, false, &k.uniformWorld[0])
	gl.UniformMatrix4fv(k.uView, 1, false, &k.uniformView[0])
	gl.UniformMatrix4fv(k.uViewProj, 1, false, &k.uniformVP[0])
}

// SetPalette selects the inverse-bind palette for subsequent parts.
func (k *Skinner) SetPalette(bones []M4) {
	n := min(len(bones), MaxBones)
	if k.dx11Palette != nil {
		if k.camera.dx11Error == nil {
			k.camera.dx11Error = k.dx11Palette(bones[:n])
		}
		return
	}
	if k.native {
		k.nativePalette = k.camera.vulkanFrame.AddSkinPalette(skinPaletteMatrices(bones[:n]))
		return
	}
	gl.Uniform1i(k.uBoneCount, int32(n))
	if n > 0 {
		gl.NamedBufferSubData(k.palette, 0, n*64, unsafe.Pointer(&bones[0][0]))
	}
}

func (k *Skinner) Delete() {
	if k == nil {
		return
	}
	if k.dx11Close != nil {
		k.dx11Close()
		k.dx11Close = nil
	}
	if k.palette == 0 {
		return
	}
	gl.DeleteBuffers(1, &k.palette)
	gl.DeleteProgram(k.prog)
	if k.indirect != nil {
		gl.DeleteProgram(k.indirect.prog)
		k.indirect = nil
	}
	for i, buffer := range k.crowdBuffers {
		if buffer != 0 {
			gl.DeleteBuffers(1, &k.crowdBuffers[i])
			removeGPUBytes(k.crowdBytes[i])
		}
	}
	k.crowdAtlas.delete()
	removeGPUBytes(MaxBones * 64)
	k.palette, k.prog = 0, 0
}

func (k *Skinner) Draw(m *SkinMesh, t *Texture, alphaRef float32) {
	k.draw(m, t, alphaRef, false)
}

// DrawTwoSided preserves D3DCULL_NONE for thin character surfaces.
func (k *Skinner) DrawTwoSided(m *SkinMesh, t *Texture, alphaRef float32) {
	k.draw(m, t, alphaRef, true)
}

func (k *Skinner) draw(m *SkinMesh, t *Texture, alphaRef float32, twoSided bool) {
	if m.Count == 0 {
		return
	}
	if k.dx11Draw != nil {
		if k.camera.dx11Error == nil {
			state := k.camera.dx11State(k.uniformWorld, k.uniformView, k.nativeAmbient, true, true)
			state.corpseFade, state.replaceAlpha = k.nativeFade, true
			state.shadow = k.camera.Shadow
			k.camera.dx11Error = k.dx11Draw(m, t, k.uniformVP, state, alphaRef, k.opacity, twoSided)
		}
		return
	}
	if k.native {
		k.drawVulkan(m, t, alphaRef, twoSided)
		return
	}
	gl.Uniform1f(k.uRef, alphaRef)
	// Native skinned surfaces use clockwise front faces, including opaque NPCs.
	if twoSided {
		gl.Disable(gl.CULL_FACE)
	} else {
		gl.Enable(gl.CULL_FACE)
		gl.FrontFace(gl.CW)
		gl.CullFace(gl.BACK)
	}
	if k.opacity < 1 {
		gl.Enable(gl.BLEND)
		gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
		gl.DepthMask(true)
	} else {
		gl.Disable(gl.BLEND)
	}
	bindDiffuse(t)
	gl.BindVertexArray(m.vao)
	gl.DrawElements(gl.TRIANGLES, m.Count, m.indexType, nil)
	gl.DepthMask(true)
	gl.Disable(gl.CULL_FACE)
	gl.FrontFace(gl.CCW)
	gl.Disable(gl.BLEND)
	drawCalls++
}

// SetAmbient selects a part's native lighting. Cloak shoulders disable D3D
// lighting and therefore use their texture at full brightness.
func (k *Skinner) SetAmbient(ambient float32) {
	if k.dx11Draw != nil || k.native {
		k.nativeAmbient = ambient
		return
	}
	gl.Uniform1f(k.uAmb, ambient)
}

// SetOpacity applies a scoped ghost alpha; Begin restores opaque drawing.
func (k *Skinner) SetOpacity(alpha float32) {
	k.opacity = alpha
	if k.dx11Draw != nil || k.native {
		return
	}
	gl.Uniform1f(k.uOpacity, alpha)
	if alpha < 1 {
		gl.Uniform1i(k.uMode, 10)
	}
}

// SetCorpseFade keeps depth writes and opaque drawing, with no blending pass.
func (k *Skinner) SetCorpseFade(fade float32) {
	fade = min(1, max(0, fade))
	if k.dx11Draw != nil || k.native {
		k.nativeFade = fade
		return
	}
	gl.Uniform1f(k.uCorpseFade, fade)
}
