package render

import (
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

type SkinInstance = vulkan.SkinInstance

// M4 and Vulkan's packed palettes both store 16 floats per matrix.
func skinPaletteMatrices(matrices []M4) [][16]float32 {
	return unsafe.Slice((*[16]float32)(unsafe.Pointer(unsafe.SliceData(matrices))), len(matrices))
}

type SkinGroup struct {
	Mesh     *SkinMesh
	Texture  *Texture
	AlphaRef float32
	Unlit    bool
	TwoSided bool
	First    int
	Count    int
}

// CrowdPalettes owns the append-only bone buffer used by the scene's camera
// passes. Reset starts a new store before subsequent draw calls use it.
type CrowdPalettes struct {
	Matrices []M4
	atlas    vertexTexels
	buffer   uint32
	capacity int
	uploaded int
}

func (p *CrowdPalettes) Reset() {
	p.Matrices = p.Matrices[:0]
	p.uploaded = 0
}

func (p *CrowdPalettes) bind() int {
	size := len(p.Matrices) * 64
	if size == 0 {
		return 0
	}
	if gl.Core33 {
		if size == p.uploaded {
			gl.BindTextureUnit(10, p.atlas.id)
			return 0
		}
		gl.ActiveTexture(gl.TEXTURE0 + 10)
		written := size - p.uploaded
		if p.uploaded > 0 && vertexTexelRows(size/vertexTexelSize) <= p.atlas.rows {
			gl.BindTexture(gl.TEXTURE_2D, p.atlas.id)
			p.atlas.uploadFloatRange(p.uploaded/vertexTexelSize, written/vertexTexelSize, unsafe.Pointer(&p.Matrices[p.uploaded/64]))
		} else {
			p.atlas.upload(false, size/vertexTexelSize, unsafe.Pointer(&p.Matrices[0]))
			written = size
		}
		p.uploaded = size
		return written
	}
	if p.buffer == 0 {
		gl.CreateBuffers(1, &p.buffer)
	}
	if p.uploaded == 0 || size > p.capacity {
		capacity := p.capacity
		if size > capacity {
			capacity = max(size, min(64<<20, 2*capacity))
		}
		gl.NamedBufferData(p.buffer, capacity, nil, gl.STREAM_DRAW)
		removeGPUBytes(uint64(p.capacity))
		addGPUBytes(uint64(capacity))
		p.capacity, p.uploaded = capacity, 0
	}
	written := size - p.uploaded
	if written > 0 {
		gl.NamedBufferSubData(p.buffer, p.uploaded, written, unsafe.Pointer(&p.Matrices[p.uploaded/64]))
		p.uploaded = size
	}
	gl.BindBufferBase(gl.SHADER_STORAGE_BUFFER, 5, p.buffer)
	return written
}

func (p *CrowdPalettes) Delete() {
	if p.buffer != 0 {
		gl.DeleteBuffers(1, &p.buffer)
		removeGPUBytes(uint64(p.capacity))
	}
	p.atlas.delete()
	*p = CrowdPalettes{}
}

func (s *Scene3D) CrowdSkinInstance(world M4) SkinInstance {
	view := s.modelView(world)
	return SkinInstance{World: world, View: view, Projection: view.Mul(s.depthProjection(s.Proj))}
}

func (k *Skinner) uploadCrowdBuffer(i int, size int, data unsafe.Pointer) {
	if k.crowdBuffers[i] == 0 {
		gl.CreateBuffers(1, &k.crowdBuffers[i])
	}
	gl.NamedBufferData(k.crowdBuffers[i], size, data, gl.STREAM_DRAW)
	removeGPUBytes(k.crowdBytes[i])
	k.crowdBytes[i] = uint64(size)
	addGPUBytes(k.crowdBytes[i])
	gl.BindBufferBase(gl.SHADER_STORAGE_BUFFER, [...]uint32{4, 6}[i], k.crowdBuffers[i])
}

func (k *Skinner) uploadCrowdInstances(instances []SkinInstance) {
	size := len(instances) * int(unsafe.Sizeof(instances[0]))
	data := unsafe.Pointer(&instances[0])
	if gl.Core33 {
		gl.ActiveTexture(gl.TEXTURE0 + 9)
		k.crowdAtlas.upload(true, size/vertexTexelSize, data)
		return
	}
	k.uploadCrowdBuffer(0, size, data)
}

// DrawCrowd preserves independent skeletal palettes while sharing material and
// draw state. Callers queue only opaque or alpha-tested world characters.
func (k *Skinner) DrawCrowd(s *Scene3D, groups []SkinGroup, instances []SkinInstance, palettes *CrowdPalettes, ambient float32) int {
	if len(instances) == 0 {
		return 0
	}
	if k.dx11Crowd != nil {
		if s.dx11Error != nil {
			return 0
		}
		written, err := k.dx11Crowd(s, groups, instances, palettes, ambient)
		s.dx11Error = err
		return written
	}
	if k.native {
		return s.drawVulkanSkinCrowd(groups, instances, palettes, ambient)
	}
	k.Begin(s, ambient)
	k.uploadCrowdInstances(instances)
	written := palettes.bind()
	gl.FrontFace(gl.CW)
	gl.CullFace(gl.BACK)
	alpha, light := float32(0), ambient
	twoSided := true // Begin disables face culling.
	var texture *Texture
	var mesh *SkinMesh
	for i, group := range groups {
		gl.Uniform1i(k.uCrowdBase, int32(group.First+1))
		if i == 0 || alpha != group.AlphaRef {
			alpha = group.AlphaRef
			gl.Uniform1f(k.uRef, alpha)
		}
		nextLight := ambient
		if group.Unlit {
			nextLight = 1
		}
		if light != nextLight {
			light = nextLight
			k.SetAmbient(light)
		}
		if twoSided != group.TwoSided {
			twoSided = group.TwoSided
			if twoSided {
				gl.Disable(gl.CULL_FACE)
			} else {
				gl.Enable(gl.CULL_FACE)
			}
		}
		if i == 0 || texture != group.Texture {
			texture = group.Texture
			bindDiffuse(texture)
		}
		if mesh != group.Mesh {
			mesh = group.Mesh
			gl.BindVertexArray(mesh.vao)
		}
		gl.DrawElementsInstanced(gl.TRIANGLES, group.Mesh.Count, group.Mesh.indexType, nil, int32(group.Count))
		drawCalls++
	}
	gl.Uniform1i(k.uCrowdBase, 0)
	gl.Disable(gl.CULL_FACE)
	gl.FrontFace(gl.CCW)
	return written
}

// RigidInstanceVisible applies the ordinary model's per-mesh occlusion test
// before a rigid attachment is added to an instanced draw.
func (s *Scene3D) RigidInstanceVisible(mesh *Mesh, world M4) bool {
	return !s.meshOccluded(mesh, world)
}

func (s *Scene3D) CrowdLimits() (paletteMatrices, instances int) {
	if s.UsesDX11() {
		return 32768, 4096
	}
	if !s.UsesVulkan() && gl.Core33 {
		return coreCrowdTexels / 4, coreCrowdTexels / 13
	}
	return 1 << 20, 1 << 14
}
