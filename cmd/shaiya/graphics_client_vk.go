package main

import (
	"image"

	"github.com/Spelunkern/Shaiya-GX/internal/app"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

type vulkanClientGraphics struct {
	window *vulkan.Window
	device *vulkan.Device
	frames [vulkan.FramesInFlight]*vulkan.Frame
	slot   int
}

func openVulkanClient(window platform.Config, cfg *app.Config, validation bool) (*platform.Window, clientGraphics, error) {
	win, err := platform.OpenVulkanWindow(window)
	if err != nil {
		return nil, nil, err
	}
	g := &vulkanClientGraphics{}
	if window.Hidden {
		g.device, err = vulkan.Open(validation)
	} else {
		g.window, err = vulkan.OpenWindow(win.Window, validation)
		if err == nil {
			g.device = g.window.Device()
			cfg.SetVSync = g.window.SetVSync
		}
	}
	if err != nil {
		win.Close()
		return nil, nil, err
	}
	g.device.EnableTextureBatches()
	width, height := win.GetFramebufferSize()
	if width <= 0 || height <= 0 {
		width, height = window.Width, window.Height
	}
	g.frames[0], err = g.device.NewFrame(uint32(width), uint32(height), false)
	if err != nil {
		g.close()
		win.Close()
		return nil, nil, err
	}
	cfg.VulkanFrame = g.frames[0]
	return win, g, nil
}

func (g *vulkanClientGraphics) draw(a *app.App, width, height int, capture bool) (image.Image, error) {
	if g.window != nil {
		if err := g.window.WaitForSlot(g.slot); err != nil {
			return nil, err
		}
	}
	if g.frames[g.slot] == nil {
		frame, err := g.device.NewFrame(uint32(width), uint32(height), false)
		if err != nil {
			return nil, err
		}
		g.frames[g.slot] = frame
	}
	frame := g.frames[g.slot]
	a.SetVulkanFrame(frame, g.slot)
	if err := frame.Resize(width, height); err != nil {
		return nil, err
	}
	a.Draw(width, height)
	if g.window == nil {
		if capture {
			return frame.Capture(vulkanClear)
		}
		return nil, frame.Render(vulkanClear)
	}
	if capture {
		img, err := g.window.PresentCapture(width, height, frame, vulkanClear)
		if img == nil {
			return nil, err
		}
		return img, err
	}
	_, err := g.window.PresentAsync(width, height, g.slot, frame, vulkanClear)
	g.slot = (g.slot + 1) % len(g.frames)
	return nil, err
}

func (g *vulkanClientGraphics) drain() {
	if g.window != nil {
		_ = g.window.Drain()
	}
}

func (g *vulkanClientGraphics) close() {
	for _, frame := range g.frames {
		if frame != nil {
			frame.Close()
		}
	}
	if g.window != nil {
		g.window.Close()
	} else {
		g.device.Close()
	}
}
