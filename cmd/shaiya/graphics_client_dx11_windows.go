package main

import (
	"image"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/app"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/dx11"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

type dx11ClientGraphics struct {
	device *dx11.Device
	vsync  bool
	hidden bool
}

func openDX11Client(window platform.Config, cfg *app.Config) (*platform.Window, clientGraphics, error) {
	window.NoClientAPI = true
	win, err := platform.Open(window)
	if err != nil {
		return nil, nil, err
	}
	width, height := win.GetFramebufferSize()
	if width <= 0 || height <= 0 {
		width, height = window.Width, window.Height
	}
	device, err := dx11.Open(unsafe.Pointer(win.GetWin32Window()), width, height)
	if err != nil {
		win.Close()
		return nil, nil, err
	}
	g := &dx11ClientGraphics{device: device, vsync: true, hidden: window.Hidden}
	cfg.SetVSync = func(enabled bool) { g.vsync = enabled }
	mips := cfg.WorldMips
	cfg.DX11 = &app.DX11Config{
		Adapter: device.AdapterName(),
		Assets:  func(arc *archive.Archive) *scene.Assets { return scene.NewDX11Assets(arc, device, mips) },
		UploadUI: func(pixels img.Texture) (*render.Texture, error) {
			return render.UploadDX11Texture(device, pixels, pixels, false)
		},
		Scene: render.NewDX11Scene3D(device), Skinner: render.NewDX11Skinner(device),
		Sprites: render.NewDX11Sprites(8192, device),
	}
	return win, g, nil
}

func (g *dx11ClientGraphics) draw(a *app.App, width, height int, capture bool) (image.Image, error) {
	if err := g.device.Resize(width, height); err != nil {
		return nil, err
	}
	if err := g.device.Clear([4]float32{0, 0, 0, 1}); err != nil {
		return nil, err
	}
	if err := a.DrawDX11(width, height); err != nil {
		return nil, err
	}
	if capture {
		frame, err := g.device.Capture()
		if err != nil || g.hidden {
			return frame, err
		}
		return frame, g.device.Present(g.vsync)
	}
	if g.hidden {
		return nil, nil
	}
	return nil, g.device.Present(g.vsync)
}

func (g *dx11ClientGraphics) drain() {}

func (g *dx11ClientGraphics) close() { g.device.Close() }
