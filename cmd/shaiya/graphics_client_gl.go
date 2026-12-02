package main

import (
	"image"

	"github.com/Spelunkern/Shaiya-GX/internal/app"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

type openGLClientGraphics struct {
	window *platform.Window
	hidden bool
}

func openGLClient(window platform.Config, cfg *app.Config) (*platform.Window, clientGraphics, error) {
	window.OpenGL33 = true
	win, err := platform.Open(window)
	if err != nil {
		return nil, nil, err
	}
	if err := render.InitWithOptions(render.InitOptions{Core33: true}); err != nil {
		win.Close()
		return nil, nil, err
	}
	cfg.SetVSync = win.SetVSync
	return win, &openGLClientGraphics{window: win, hidden: window.Hidden}, nil
}

func (g *openGLClientGraphics) draw(a *app.App, width, height int, capture bool) (image.Image, error) {
	gl.Viewport(0, 0, int32(width), int32(height))
	gl.ClearColor(0, 0, 0, 1)
	gl.ClearDepth(1)
	gl.DepthMask(true)
	gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
	a.Draw(width, height)
	var frame image.Image
	var err error
	if capture {
		frame, err = render.CaptureFramebuffer(width, height)
	}
	if !g.hidden {
		g.window.SwapBuffers()
	}
	return frame, err
}

func (g *openGLClientGraphics) drain() {}
func (g *openGLClientGraphics) close() {}
