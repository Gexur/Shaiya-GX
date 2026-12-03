package app

import (
	"errors"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

type DX11Config struct {
	BeginTiming  func() float64
	EndTiming    func()
	VideoMemory  func() (uint64, uint64)
	Brightness   func(int) error
	SceneSamples int
	BeginScene   func(int, int, int) error
	EndScene     func() error
	Adapter      string
	Assets       func(*archive.Archive) *scene.Assets
	UploadUI     render.TextureUploader
	Scene        *render.Scene3D
	Skinner      *render.Skinner
	Sprites      *render.Sprites
}

// DrawDX11 renders the shared frame into the Direct3D back buffer.
func (a *App) DrawDX11(width, height int) error {
	a.scene3d.SetReverseDepth(true)
	if !a.cfg.ParityCapture {
		p := &a.performance
		stats := p.device
		stats.Frame++
		stats.Draws = render.DrawCalls()
		stats.Milliseconds = a.cfg.DX11.BeginTiming()
		defer a.cfg.DX11.EndTiming()
		if now := time.Now(); !now.Before(p.nextDeviceMemoryPoll) {
			stats.Bytes, stats.Capacity = a.cfg.DX11.VideoMemory()
			p.nextDeviceMemoryPoll = now.Add(250 * time.Millisecond)
		}
		p.sampleDevice(a.frameDT, stats)
	}
	if err := a.drawFrame(width, height); err != nil {
		return err
	}
	if err := errors.Join(a.assets.RenderError(), a.scene3d.DX11Error(), a.sprites.DX11Error()); err != nil {
		return err
	}
	return a.cfg.DX11.Brightness(a.clientSettings().Brightness)
}
