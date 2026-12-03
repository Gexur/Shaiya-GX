package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/gl"

type effectPassState struct {
	active, repeat bool
	src, dst       uint32
	texture        *Texture
}

// BeginEffects establishes state common to consecutive transparent EFT draws.
// Material changes keep their original order; no depth is written.
func (s *Scene3D) BeginEffects() {
	s.Begin()
	if s.UsesDX11() {
		s.effectPass.active = s.dx11EffectQueue != nil
		return
	}
	if s.UsesVulkan() {
		s.effectPass.active = s.vulkanFrame.Device().SupportsEffectBatches()
		if s.effectPass.active {
			s.vulkanEffects.geometry.Trim()
		}
		return
	}
	s.effectPass = effectPassState{active: true, src: ^uint32(0), dst: ^uint32(0)}
	gl.Uniform1i(s.uMode, 3)
	gl.Uniform1i(s.uLit, 0)
	gl.Uniform2f(s.uUVOff, 0, 0)
	gl.Enable(gl.BLEND)
	gl.DepthMask(false)
}

func (s *Scene3D) EndEffects() {
	if s.UsesDX11() {
		s.flushDX11Effects()
		s.effectPass = effectPassState{}
		s.End()
		return
	}
	if s.UsesVulkan() {
		s.flushVulkanEffects()
		s.effectPass = effectPassState{}
		s.End()
		return
	}
	s.flushEffectQueue()
	if s.effectPass.texture != nil && s.effectPass.repeat {
		s.effectPass.texture.SetWrap(false)
	}
	s.effectPass = effectPassState{}
	s.End()
}

func (s *Scene3D) effectMaterial(t *Texture, src, dst uint32, repeat bool) {
	p := &s.effectPass
	if !p.active {
		gl.Uniform1i(s.uMode, 3)
		gl.Uniform1i(s.uLit, 0)
		gl.Uniform2f(s.uUVOff, 0, 0)
		gl.Enable(gl.BLEND)
		gl.BlendFunc(src, dst)
		gl.DepthMask(false)
		t.SetWrap(repeat)
		gl.BindTextureUnit(0, t.ID)
		return
	}
	s.effectBlend(src, dst)
	if p.texture == t && p.repeat == repeat {
		return
	}
	if p.texture != t {
		if p.texture != nil && p.repeat {
			p.texture.SetWrap(false)
		}
		gl.BindTextureUnit(0, t.ID)
	}
	t.SetWrap(repeat)
	p.texture, p.repeat = t, repeat
}

func (s *Scene3D) effectBlend(src, dst uint32) {
	p := &s.effectPass
	if p.src != src || p.dst != dst {
		gl.BlendFunc(src, dst)
		p.src, p.dst = src, dst
	}
}

// DrawEffectBatch preserves particle order within one emitter while sharing
// geometry, material and draw call; each instance has its own tint.
func (s *Scene3D) DrawEffectBatch(m *Mesh, t *Texture, worlds []M4, colors [][4]float32, source, destination int32, clampTexture ...bool) {
	s.drawEffectBatch(m, t, worlds, colors, source, destination, len(clampTexture) != 0 && clampTexture[0], false)
}

// DrawVisibleEffectBatch submits instances already filtered against this pass.
func (s *Scene3D) DrawVisibleEffectBatch(m *Mesh, t *Texture, worlds []M4, colors [][4]float32, source, destination int32, clamp bool) {
	if len(worlds) == 1 && len(colors) == 1 {
		s.drawEffect(m, t, worlds[0], colors[0], source, destination, clamp, true)
		return
	}
	s.drawEffectBatch(m, t, worlds, colors, source, destination, clamp, true)
}

func (s *Scene3D) drawEffectBatch(m *Mesh, t *Texture, worlds []M4, colors [][4]float32, source, destination int32, clamp, checked bool) {
	src, dst, ok := EFTBlend(source, destination)
	if !ok || t == nil || m == nil || m.Count == 0 || len(worlds) == 0 || len(worlds) != len(colors) {
		return
	}
	if !checked {
		worlds, colors = s.visibleEffectInstances(m, worlds, colors)
		if len(worlds) == 0 {
			return
		}
	}
	if s.UsesDX11() {
		if s.queueDX11Effects(m, t, worlds, colors, source, destination, !clamp) {
			return
		}
		s.submitDX11Instances(m, t, worlds, colors, dx11ModelStyle{
			tint: [4]float32{1, 1, 1, 1}, alphaRef: -1, effect: true,
			effectSource: source, effectDestination: destination, effectRepeat: !clamp,
		})
		return
	}
	if s.UsesVulkan() {
		if s.queueVulkanPackedEffect(m, t, worlds, colors, src, dst, !clamp, nil) {
			return
		}
		previous := t.repeat
		t.repeat = !clamp
		s.queueVulkanTinted(m, nil, nil, worlds, colors, vulkanEffectStyle(t, colors[0], src, dst))
		t.repeat = previous
		return
	}
	if !s.supportsInstanceColors(len(worlds)) {
		for i, world := range worlds {
			s.drawEffect(m, t, world, colors[i], source, destination, clamp, true)
		}
		return
	}
	repeat := !clamp
	if s.queueEffect(m, t, worlds, colors, nil, nil, src, dst, repeat) {
		return
	}
	s.flushEffectQueue()
	s.uploadInstances(worlds, colors)
	gl.Uniform1i(s.uInstanced, 1)
	gl.Uniform4f(s.uTint, 1, 1, 1, 1)
	s.effectMaterial(t, src, dst, repeat)
	s.drawInstances(m)
	if !s.effectPass.active {
		t.SetWrap(false)
	}
	gl.Uniform1i(s.uInstanceColorOffset, 0)
}

// DrawGroundItems uses the native unlit texture-factor colour while retaining
// scene fog and depth. Independent factors share a single instanced draw.
func (s *Scene3D) DrawGroundItems(m *Mesh, t *Texture, worlds []M4, colors [][4]float32) {
	if m == nil || m.Count == 0 || t == nil || len(worlds) == 0 || len(worlds) != len(colors) {
		return
	}
	worlds, colors = s.visibleEffectInstances(m, worlds, colors)
	if len(worlds) == 0 {
		return
	}
	if s.UsesDX11() {
		s.submitDX11Instances(m, t, worlds, colors,
			dx11ModelStyle{tint: [4]float32{1, 1, 1, 1}, alphaRef: .5})
		return
	}
	if s.UsesVulkan() {
		style := vulkanSceneStyle{mode: 8, alphaRef: .5}
		style.textures[0] = t
		s.queueVulkanTinted(m, nil, nil, worlds, colors, style)
		return
	}
	gl.Uniform1i(s.uMode, 8)
	gl.Uniform1i(s.uLit, 0)
	gl.Uniform1f(s.uRef, .5)
	s.blend(false)
	gl.DepthMask(true)
	bindDiffuse(t)
	if !s.supportsInstanceColors(len(worlds)) {
		for i, world := range worlds {
			s.setWorld(world)
			gl.Uniform4fv(s.uTint, 1, &colors[i][0])
			m.Draw()
		}
		return
	}
	s.uploadInstances(worlds, colors)
	gl.Uniform1i(s.uInstanced, 1)
	gl.Uniform4f(s.uTint, 1, 1, 1, 1)
	s.drawInstances(m)
	gl.Uniform1i(s.uInstanceColorOffset, 0)
}

// DrawEffectMesh shares one GPU stream across every 3DE particle and cast.
func (s *Scene3D) DrawEffectMesh(vertices []Vertex, indices []uint32, t *Texture, world M4, color [4]float32, source, destination int32) {
	if s.UsesDX11() || s.UsesVulkan() {
		s.DrawEffectMeshBatch(vertices, indices, t, []M4{world}, [][4]float32{color}, source, destination)
		return
	}
	s.flushEffectQueue()
	if s.effectStream == nil {
		s.effectStream = NewStreamMesh()
	}
	s.effectStream.Stream(vertices, indices)
	s.DrawEffect(s.effectStream, t, world, color, source, destination)
}

// DrawEffectMeshBatch shares one sampled 3DE pose among consecutive
// particles, preserving their order and individual transforms and colors.
func (s *Scene3D) DrawEffectMeshBatch(vertices []Vertex, indices []uint32, t *Texture, worlds []M4, colors [][4]float32, source, destination int32) {
	if len(worlds) == 0 || len(worlds) != len(colors) {
		return
	}
	if s.UsesDX11() {
		if s.dx11Error != nil || t == nil || len(vertices) == 0 || len(indices) == 0 {
			return
		}
		mesh, err := s.dx11Mesh(vertices, indices)
		if err != nil {
			s.dx11Error = err
			return
		}
		defer mesh.Delete()
		s.flushDX11Effects()
		active := s.effectPass.active
		s.effectPass.active = false
		s.DrawEffectBatch(mesh, t, worlds, colors, source, destination)
		s.effectPass.active = active
		return
	}
	if s.UsesVulkan() {
		src, dst, ok := EFTBlend(source, destination)
		if !ok || t == nil || len(vertices) == 0 || len(indices) == 0 {
			return
		}
		s.flushVulkanEffects()
		if len(worlds) == 1 || s.vulkanFrame.Device().SupportsInstanceColor() {
			var shape Mesh
			shape.updateBounds(vertices)
			worlds, colors = s.visibleEffectInstances(&shape, worlds, colors)
			previous := t.repeat
			t.repeat = true
			s.queueVulkanTinted(nil, vertices, indices, worlds, colors, vulkanEffectStyle(t, [4]float32{}, src, dst))
			t.repeat = previous
			return
		}
		mesh, err := NewVulkanMesh(s.vulkanFrame.Device(), vertices, indices)
		if err != nil {
			s.vulkanFrame.RecordError(err)
			return
		}
		defer mesh.Delete()
		s.DrawEffectBatch(mesh, t, worlds, colors, source, destination)
		return
	}
	s.flushEffectQueue()
	if s.effectStream == nil {
		s.effectStream = NewStreamMesh()
	}
	s.effectStream.Stream(vertices, indices)
	if len(worlds) == 1 {
		s.DrawEffect(s.effectStream, t, worlds[0], colors[0], source, destination)
	} else {
		s.DrawEffectBatch(s.effectStream, t, worlds, colors, source, destination)
	}
}

// EFTBlend follows the authored catalog at Game.exe 0x6ccc34, not D3D enums.
func EFTBlend(source, destination int32) (uint32, uint32, bool) {
	f := [...]uint32{gl.ZERO, gl.ONE, gl.SRC_COLOR, gl.ONE_MINUS_SRC_COLOR, gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA, gl.DST_ALPHA, gl.ONE_MINUS_DST_ALPHA, gl.DST_COLOR, gl.ONE_MINUS_DST_COLOR, gl.SRC_ALPHA_SATURATE, gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA}
	if source < 0 || source >= int32(len(f)) || destination < 0 || destination >= int32(len(f)) {
		return 0, 0, false
	}
	s, d := f[source], f[destination]
	if source == 11 {
		d = gl.ONE_MINUS_SRC_ALPHA
	} else if source == 12 {
		d = gl.SRC_ALPHA
	}
	return s, d, true
}

// EffectZeroAlphaIsInvisible reports whether a zero-alpha fragment contributes
// nothing and preserves the destination under the authored blend mode.
func EffectZeroAlphaIsInvisible(source, destination int32) bool {
	src, dst, ok := EFTBlend(source, destination)
	return ok && src == gl.SRC_ALPHA && (dst == gl.ONE || dst == gl.ONE_MINUS_SRC_ALPHA)
}

// DrawEffect renders texture * vertex-equivalent tint, depth tested without
// depth writes (0x55cb10, native_effect_ports.cpp and native_controller_state.cpp).
func (s *Scene3D) DrawEffect(m *Mesh, t *Texture, world M4, color [4]float32, source, destination int32, clampTexture ...bool) {
	s.drawEffect(m, t, world, color, source, destination, len(clampTexture) != 0 && clampTexture[0], false)
}

func (s *Scene3D) drawEffect(m *Mesh, t *Texture, world M4, color [4]float32, source, destination int32, clamp, checked bool) {
	src, dst, ok := EFTBlend(source, destination)
	if !ok || t == nil || m == nil || m.Count == 0 || (!checked && s.meshOccluded(m, world)) {
		return
	}
	if s.UsesDX11() {
		if s.queueDX11Effects(m, t, []M4{world}, [][4]float32{color}, source, destination, !clamp) {
			return
		}
		s.submitDX11Model(m, t, world, dx11ModelStyle{
			tint: color, alphaRef: -1, effect: true,
			effectSource: source, effectDestination: destination, effectRepeat: !clamp,
		})
		return
	}
	if s.UsesVulkan() {
		s.drawVulkanEffect(m, t, world, color, src, dst, clamp)
		return
	}
	repeat := !clamp
	if s.effectPass.active {
		if s.queueEffect(m, t, []M4{world}, [][4]float32{color}, nil, nil, src, dst, repeat) {
			return
		}
	}
	s.flushEffectQueue()
	s.setWorld(world)
	gl.Uniform4fv(s.uTint, 1, &color[0])
	s.effectMaterial(t, src, dst, repeat)
	m.Draw()
	if !s.effectPass.active {
		t.SetWrap(false)
	}
}

func (s *Scene3D) queueDX11Effects(mesh *Mesh, texture *Texture, worlds []M4, colors [][4]float32, source, destination int32, repeat bool) bool {
	if !s.effectPass.active || s.dx11Error != nil {
		return false
	}
	if s.dx11EffectQueue(s, mesh, texture, worlds, colors, source, destination, repeat) {
		return true
	}
	s.flushDX11Effects()
	return false
}

func (s *Scene3D) flushDX11Effects() {
	if s.effectPass.active {
		s.dx11EffectFlush(s)
	}
}
