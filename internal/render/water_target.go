package render

import (
	"fmt"
	"log"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/shaders"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// WaterTarget owns a reusable color/depth target for the reflected scene.
type WaterTarget struct {
	dx11Capture          func([4]float32, bool, func()) error
	dx11Close            func()
	dx11Ready            bool
	native               *vulkan.Frame
	spare, last          *vulkan.Frame
	nativeTexture        *Texture
	toneFailed           bool
	fbo, color, depth    uint32
	toneProgram, toneVAO uint32
	toneExponent         int32
	width, height        int32
	bytes                uint64
}

func (s *Scene3D) NewWaterTarget(width, height int) (*WaterTarget, error) {
	if s.UsesDX11() {
		return s.dx11NewWater(width, height)
	}
	if !s.UsesVulkan() {
		return NewWaterTarget(width, height)
	}
	frame, err := s.vulkanFrame.Device().NewFrame(uint32(width), uint32(height), false)
	if err != nil {
		return nil, err
	}
	return &WaterTarget{native: frame, width: int32(width), height: int32(height)}, nil
}

// CaptureWaterTarget redirects the scene and skinning draws through the
// requested camera target while preserving the parent frame.
func (s *Scene3D) CaptureWaterTarget(target *WaterTarget, clear V3, region ScreenRegion, draw func()) {
	if target.dx11Capture != nil {
		err := target.dx11Capture([4]float32{clear[0], clear[1], clear[2], 1}, s.ReverseDepth && !s.Shadow, draw)
		target.dx11Ready = err == nil && s.dx11Error == nil
		if err != nil {
			s.dx11Error = err
		}
		return
	}
	if target.native == nil {
		target.CaptureRegion(clear, region, draw)
		return
	}
	current := s.vulkanFrame
	frame := target.native
	if s.vulkanSlot != 0 {
		if target.spare == nil {
			var err error
			target.spare, err = current.Device().NewFrame(uint32(target.width), uint32(target.height), false)
			if err != nil {
				current.RecordError(err)
				return
			}
		}
		frame = target.spare
	}
	s.vulkanFrame = frame
	defer func() { s.vulkanFrame = current }()
	frame.Reset()
	if s.ReverseDepth && !s.Shadow {
		frame.SetDepthClear(0)
	}
	if region != FullScreenRegion {
		x, y, w, h := region.Pixels(target.width, target.height)
		frame.SetSceneScissor(x, y, w, h)
	}
	draw()
	image, err := current.QueueTexture(frame, [4]float32{clear[0], clear[1], clear[2], 1})
	if err != nil {
		current.RecordError(err)
		return
	}
	target.last = frame
	if target.nativeTexture == nil || target.nativeTexture.vulkan != image {
		target.nativeTexture = &Texture{W: int(target.width), H: int(target.height), vulkan: image}
	}
}

// Ready reports whether a native parent has submitted the last capture.
func (t *WaterTarget) Ready() bool {
	if t.dx11Capture != nil {
		return t.dx11Ready
	}
	return t.native == nil || (t.last != nil && t.last.TextureReady())
}

func NewWaterTarget(width, height int) (*WaterTarget, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("water target: invalid size %dx%d", width, height)
	}
	t := &WaterTarget{width: int32(width), height: int32(height)}
	gl.CreateFramebuffers(1, &t.fbo)
	gl.CreateTextures(gl.TEXTURE_2D, 1, &t.color)
	gl.TextureStorage2D(t.color, 1, gl.RGBA8, t.width, t.height)
	gl.TextureParameteri(t.color, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
	gl.TextureParameteri(t.color, gl.TEXTURE_MAG_FILTER, gl.LINEAR)
	gl.TextureParameteri(t.color, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TextureParameteri(t.color, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	gl.CreateRenderbuffers(1, &t.depth)
	gl.NamedRenderbufferStorage(t.depth, gl.DEPTH_COMPONENT32F, t.width, t.height)
	gl.NamedFramebufferTexture(t.fbo, gl.COLOR_ATTACHMENT0, t.color, 0)
	gl.NamedFramebufferRenderbuffer(t.fbo, gl.DEPTH_ATTACHMENT, gl.RENDERBUFFER, t.depth)
	if status := gl.CheckNamedFramebufferStatus(t.fbo, gl.FRAMEBUFFER); status != gl.FRAMEBUFFER_COMPLETE {
		t.Delete()
		return nil, fmt.Errorf("color/depth framebuffer %dx%d incomplete: status %#x", width, height, status)
	}
	t.bytes = uint64(width) * uint64(height) * 8
	addGPUBytes(t.bytes)
	return t, nil
}

// Capture preserves target bindings, viewport, scissor and clear values.
// The caller restores its camera and scene program after the callback.
func (t *WaterTarget) Capture(clear V3, draw func()) {
	t.CaptureRegion(clear, FullScreenRegion, draw)
}

// CaptureRegion leaves the sampling coordinates and target size unchanged.
func (t *WaterTarget) CaptureRegion(clear V3, region ScreenRegion, draw func()) {
	var framebuffer, read int32
	var viewport, scissor [4]int32
	var color [4]float32
	var depth float64
	gl.GetIntegerv(gl.DRAW_FRAMEBUFFER_BINDING, &framebuffer)
	gl.GetIntegerv(gl.READ_FRAMEBUFFER_BINDING, &read)
	gl.GetIntegerv(gl.VIEWPORT, &viewport[0])
	gl.GetIntegerv(gl.SCISSOR_BOX, &scissor[0])
	gl.GetFloatv(gl.COLOR_CLEAR_VALUE, &color[0])
	gl.GetDoublev(gl.DEPTH_CLEAR_VALUE, &depth)
	scissored := gl.IsEnabled(gl.SCISSOR_TEST)
	gl.BindFramebuffer(gl.FRAMEBUFFER, t.fbo)
	gl.Viewport(0, 0, t.width, t.height)
	gl.Disable(gl.SCISSOR_TEST)
	gl.DepthMask(true)
	gl.ClearDepth(depth)
	gl.ClearColor(clear[0], clear[1], clear[2], 1)
	gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
	if region != FullScreenRegion {
		x, y, w, h := region.Pixels(t.width, t.height)
		gl.Scissor(x, y, w, h)
		gl.Enable(gl.SCISSOR_TEST)
	}
	restoreAlpha := KeepSceneAlphaOpaque()
	draw()
	restoreAlpha()
	gl.BindFramebuffer(gl.DRAW_FRAMEBUFFER, uint32(framebuffer))
	gl.BindFramebuffer(gl.READ_FRAMEBUFFER, uint32(read))
	gl.Viewport(viewport[0], viewport[1], viewport[2], viewport[3])
	gl.Scissor(scissor[0], scissor[1], scissor[2], scissor[3])
	if scissored {
		gl.Enable(gl.SCISSOR_TEST)
	} else {
		gl.Disable(gl.SCISSOR_TEST)
	}
	gl.ClearColor(color[0], color[1], color[2], color[3])
	gl.ClearDepth(depth)
}

func (t *WaterTarget) Delete() {
	if t == nil {
		return
	}
	if t.dx11Close != nil {
		t.dx11Close()
		*t = WaterTarget{}
		return
	}
	if t.native != nil {
		t.native.Close()
		if t.spare != nil {
			t.spare.Close()
		}
		*t = WaterTarget{}
		return
	}
	if t.toneProgram != 0 {
		gl.DeleteProgram(t.toneProgram)
	}
	gl.DeleteVertexArrays(1, &t.toneVAO)
	gl.DeleteFramebuffers(1, &t.fbo)
	gl.DeleteTextures(1, &t.color)
	gl.DeleteRenderbuffers(1, &t.depth)
	removeGPUBytes(t.bytes)
	*t = WaterTarget{}
}

// Present copies the captured color to the restored caller target. Depth stays
// in the float target; annotations sample it before this copy.
func (t *WaterTarget) Present() {
	var draw int32
	var viewport [4]int32
	gl.GetIntegerv(gl.DRAW_FRAMEBUFFER_BINDING, &draw)
	gl.GetIntegerv(gl.VIEWPORT, &viewport[0])
	gl.BlitNamedFramebuffer(t.fbo, uint32(draw), 0, 0, t.width, t.height, viewport[0], viewport[1], viewport[0]+viewport[2], viewport[1]+viewport[3], gl.COLOR_BUFFER_BIT, gl.NEAREST)
}

// PresentBrightness applies the original windowed power curve (0x541540),
// without changing the desktop gamma ramp. The existing frame target supplies
// the source, so no extra scene capture or texture allocation is needed.
func (t *WaterTarget) PresentBrightness(level int) {
	if t.toneFailed {
		t.Present()
		return
	}
	if t.toneProgram == 0 {
		p, err := Program("water tone", glowVS, shaders.ToneFragment)
		if err != nil {
			log.Printf("brightness shader: %v", err)
			t.toneFailed = true
			t.Present()
			return
		}
		t.toneProgram = p
		t.toneExponent = gl.GetUniformLocation(p, gl.Str("exponent\x00"))
		gl.CreateVertexArrays(1, &t.toneVAO)
	}
	var program, vao, active, texture int32
	gl.GetIntegerv(gl.CURRENT_PROGRAM, &program)
	gl.GetIntegerv(gl.VERTEX_ARRAY_BINDING, &vao)
	gl.GetIntegerv(gl.ACTIVE_TEXTURE, &active)
	gl.ActiveTexture(gl.TEXTURE0)
	gl.GetIntegerv(gl.TEXTURE_BINDING_2D, &texture)
	gl.ActiveTexture(uint32(active))
	caps := [...]uint32{gl.BLEND, gl.DEPTH_TEST, gl.CULL_FACE, gl.SCISSOR_TEST, gl.CLIP_DISTANCE0}
	var enabled [len(caps)]bool
	for i, c := range caps {
		enabled[i] = gl.IsEnabled(c)
		gl.Disable(c)
	}
	gl.UseProgram(t.toneProgram)
	gl.BindVertexArray(t.toneVAO)
	gl.BindTextureUnit(0, t.color)
	gl.Uniform1f(t.toneExponent, shaders.BrightnessExponent(level))
	gl.DrawArrays(gl.TRIANGLES, 0, 3)
	drawCalls++
	gl.BindTextureUnit(0, uint32(texture))
	gl.UseProgram(uint32(program))
	gl.BindVertexArray(uint32(vao))
	for i, c := range caps {
		if enabled[i] {
			gl.Enable(c)
		}
	}
}
