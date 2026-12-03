package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/gl"

var uiPixelScale = 1.0

// SetUIScale tells InViewport how many framebuffer pixels one UI unit is.
func SetUIScale(k float64) { uiPixelScale = k }

// ClearBackground replaces only the colour buffer and preserves the caller's
// clear colour; the world depth and later UI passes keep their existing state.
func ClearBackground(color V3) {
	clear := [4]float32{color[0], color[1], color[2], 1}
	gl.ClearBufferfv(gl.COLOR, 0, &clear[0])
}

func (s *Scene3D) ClearBackground(color V3) {
	if s.UsesDX11() {
		if s.dx11Error == nil {
			s.dx11Error = s.dx11Clear([4]float32{color[0], color[1], color[2], 1})
		}
		return
	}
	if s.UsesVulkan() {
		s.vulkanFrame.SetBackground([4]float32{color[0], color[1], color[2], 1})
		return
	}
	ClearBackground(color)
}

// InViewport draws a 3D UI region without clearing its background or changing
// the enclosing viewport/scissor. Coordinates are framebuffer pixels from top left.
//
// When the UI is drawn in a virtual window (SetUIScale < 1), x, y, w, h and
// screenHeight are virtual units and are converted to framebuffer pixels.
func InViewport(x, y, w, h, screenHeight int, draw func()) {
	x, y, w, h = viewportRect(x, y, w, h, screenHeight)
	drawInViewport(x, y, w, h, draw)
}

func (s *Scene3D) InViewport(x, y, w, h, screenHeight int, draw func()) {
	if s.UsesDX11() {
		if s.dx11Error != nil || w <= 0 || h <= 0 {
			return
		}
		x, y, w, h = topLeftViewportRect(x, y, w, h)
		if err := s.dx11Viewport(x, y, w, h, draw); err != nil {
			s.dx11Error = err
		}
		return
	}
	if !s.UsesVulkan() {
		InViewport(x, y, w, h, screenHeight, draw)
		return
	}
	x, y, w, h = viewportRect(x, y, w, h, screenHeight)
	s.vulkanFrame.InViewport(x, y, w, h, draw)
}

func viewportRect(x, y, w, h, screenHeight int) (int, int, int, int) {
	if k := uiPixelScale; k != 1 {
		x0, y0 := int(float64(x)*k+.5), int(float64(y)*k+.5)
		x1, y1 := int(float64(x+w)*k+.5), int(float64(y+h)*k+.5)
		x, y, w, h, screenHeight = x0, y0, max(1, x1-x0), max(1, y1-y0), int(float64(screenHeight)*k+.5)
	}
	return x, screenHeight - y - h, w, h
}

func drawInViewport(x, y, w, h int, draw func()) {
	var viewport, scissor [4]int32
	var clearDepth float64
	gl.GetIntegerv(gl.VIEWPORT, &viewport[0])
	gl.GetIntegerv(gl.SCISSOR_BOX, &scissor[0])
	gl.GetDoublev(gl.DEPTH_CLEAR_VALUE, &clearDepth)
	enabled := gl.IsEnabled(gl.SCISSOR_TEST)
	gl.Viewport(int32(x), int32(y), int32(w), int32(h))
	gl.Scissor(int32(x), int32(y), int32(w), int32(h))
	gl.Enable(gl.SCISSOR_TEST)
	gl.DepthMask(true)
	// UI previews use ordinary depth independently of the world's reverse Z.
	gl.ClearDepth(1)
	gl.Clear(gl.DEPTH_BUFFER_BIT)
	draw()
	gl.ClearDepth(clearDepth)
	gl.Viewport(viewport[0], viewport[1], viewport[2], viewport[3])
	gl.Scissor(scissor[0], scissor[1], scissor[2], scissor[3])
	if !enabled {
		gl.Disable(gl.SCISSOR_TEST)
	}
}

func topLeftViewportRect(x, y, w, h int) (int, int, int, int) {
	k := uiPixelScale
	x0, y0 := int(float64(x)*k+.5), int(float64(y)*k+.5)
	x1, y1 := int(float64(x+w)*k+.5), int(float64(y+h)*k+.5)
	return x0, y0, max(1, x1-x0), max(1, y1-y0)
}
