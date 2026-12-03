package app

import (
	"errors"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

type DX11Config struct {
	Brightness      func(int) error
	BeginSceneScale func(int, int) error
	EndSceneScale   func() error
	Adapter         string
	Assets          func(*archive.Archive) *scene.Assets
	UploadUI        render.TextureUploader
	Scene           *render.Scene3D
	Skinner         *render.Skinner
	Sprites         *render.Sprites
}

// DrawDX11 renders the shared frame into the Direct3D back buffer.
func (a *App) DrawDX11(width, height int) error {
	a.scene3d.SetReverseDepth(true)
	if err := a.drawFrame(width, height); err != nil {
		return err
	}
	if err := errors.Join(a.assets.RenderError(), a.scene3d.DX11Error(), a.sprites.DX11Error()); err != nil {
		return err
	}
	return a.cfg.DX11.Brightness(a.clientSettings().Brightness)
}
