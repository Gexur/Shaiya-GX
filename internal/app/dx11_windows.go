package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/dx11"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// NewDX11Config connects application resources to the Windows device.
func NewDX11Config(device *dx11.Device, mips img.MipReference) *DX11Config {
	device.SetReverseDepth(true)
	return &DX11Config{
		BeginTiming: device.BeginTiming, EndTiming: device.EndTiming, VideoMemory: device.VideoMemory,
		Adapter: device.AdapterName(), Brightness: device.ApplyBrightness,
		SceneSamples: device.SceneSamples(), BeginScene: device.BeginScene, EndScene: device.EndScene,
		Assets: func(arc *archive.Archive) *scene.Assets { return scene.NewDX11Assets(arc, device, mips) },
		UploadUI: func(pixels img.Texture) (*render.Texture, error) {
			return render.UploadDX11Texture(device, pixels, pixels, false)
		},
		Scene: render.NewDX11Scene3D(device), Skinner: render.NewDX11Skinner(device),
		Sprites: render.NewDX11Sprites(8192, device),
	}
}
