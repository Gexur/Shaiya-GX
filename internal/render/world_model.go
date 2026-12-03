package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// Only proven coincident front/back sheets are culled. Ordinary unpaired
// sheets stay two-sided, including cutout vegetation and thin decorations.
func beginWorldFaces(m *Mesh) bool {
	return beginModelFaces(m != nil && m.CullBack)
}

func beginModelFaces(cullBack bool) bool {
	if !cullBack {
		gl.Disable(gl.CULL_FACE)
		gl.FrontFace(gl.CCW)
		return false
	}
	gl.Enable(gl.CULL_FACE)
	gl.FrontFace(gl.CW)
	gl.CullFace(gl.BACK)
	return true
}
func endModelFaces(culled bool) {
	if culled {
		gl.Disable(gl.CULL_FACE)
		gl.FrontFace(gl.CCW)
	}
}

func (s *Scene3D) DrawWorldModel(m *Mesh, t *Texture, world M4, alphaRef float32) {
	if s.UsesDX11() {
		if !s.meshOccluded(m, world) {
			s.DrawVisibleWorldModel(m, t, world, alphaRef)
		}
		return
	}
	if s.UsesVulkan() {
		if m != nil && !s.meshOccluded(m, world) {
			s.DrawVisibleWorldModel(m, t, world, alphaRef)
		}
		return
	}
	culled := beginWorldFaces(m)
	s.DrawModel(m, t, world, alphaRef, false)
	endModelFaces(culled)
}

// DrawVisibleWorldModel accepts geometry already tested against its mesh bounds.
func (s *Scene3D) DrawVisibleWorldModel(m *Mesh, t *Texture, world M4, alphaRef float32) {
	if s.UsesDX11() {
		s.submitDX11Model(m, t, world, dx11ModelStyle{tint: [4]float32{1, 1, 1, 1}, alphaRef: alphaRef, lit: true, cullBack: m != nil && m.CullBack})
		return
	}
	if s.UsesVulkan() {
		s.drawVulkanModel(m, t, world, alphaRef, false, true, m != nil && m.CullBack)
		return
	}
	culled := beginWorldFaces(m)
	s.drawVisibleModel(m, t, world, alphaRef, false, true)
	endModelFaces(culled)
}

func (s *Scene3D) WorldMeshHidden(m *Mesh, world M4) bool { return s.meshOccluded(m, world) }

func (s *Scene3D) DrawWorldInstanced(m *Mesh, t *Texture, alphaRef float32) {
	if s.UsesDX11() {
		s.submitDX11Instances(m, t, s.dx11Instances, nil,
			dx11ModelStyle{tint: [4]float32{1, 1, 1, 1}, alphaRef: alphaRef, lit: true, cullBack: m != nil && m.CullBack})
		return
	}
	if s.UsesVulkan() {
		s.drawVulkanInstances(m, t, alphaRef, m != nil && m.CullBack)
		return
	}
	culled := beginWorldFaces(m)
	s.DrawInstanced(m, t, alphaRef)
	endModelFaces(culled)
}

// BeginTranslucentWorldModels uses the WLD blended pass state, with depth
// testing against the opaque scene and no alpha test or depth writes.
func (s *Scene3D) BeginTranslucentWorldModels() {
	s.Begin()
	if s.UsesDX11() || s.UsesVulkan() {
		return
	}
	gl.Uniform1i(s.uMode, 0)
	gl.Uniform1f(s.uRef, -1)
	s.blend(true)
	gl.DepthMask(false)
}

func (s *Scene3D) DrawTranslucentWorldModel(m *Mesh, t *Texture, worlds []M4, lit bool) {
	if m == nil || m.Count == 0 || len(worlds) == 0 {
		return
	}
	if s.UsesDX11() {
		s.submitDX11Instances(m, t, worlds, nil,
			dx11ModelStyle{tint: [4]float32{1, 1, 1, 1}, alphaRef: -1, blend: true, lit: lit})
		return
	}
	if s.UsesVulkan() {
		style := vulkanSceneStyle{alphaRef: -1, lit: lit, blend: vulkan.MeshAlpha, noDepthWrite: true}
		style.textures[0] = t
		s.queueVulkanInstances(m, worlds, style)
		return
	}
	lighting := int32(0)
	if lit {
		lighting = 1
	}
	gl.Uniform1i(s.uLit, lighting)
	bindDiffuse(t)
	if len(worlds) == 1 {
		s.setWorld(worlds[0])
		m.Draw()
		return
	}
	s.SetInstances(worlds)
	gl.Uniform1i(s.uInstanced, 1)
	s.drawInstances(m)
}

func (s *Scene3D) EndTranslucentWorldModels() {
	if s.UsesDX11() || s.UsesVulkan() {
		return
	}
	gl.DepthMask(true)
	s.blend(false)
}
