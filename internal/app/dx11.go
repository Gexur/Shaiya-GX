package app

import (
	"errors"
	"fmt"

	"github.com/Spelunkern/Shaiya-GX/internal/game"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

type DX11Config struct {
	Adapter  string
	Assets   func(*archive.Archive) *scene.Assets
	UploadUI render.TextureUploader
	Scene    *render.Scene3D
	Skinner  *render.Skinner
	Sprites  *render.Sprites
}

// DrawDX11 draws the screens supported by the experimental Windows backend.
func (a *App) DrawDX11(width, height int) error {
	switch a.screen {
	case screenLogin, screenServers:
		if backdrop := a.loginBackdrop(); backdrop != nil {
			backdrop.Update(a.frameDT)
			backdrop.Draw(a.scene3d, projectionAspect(width, height))
		}
	case screenCharacters:
		if a.state != nil && (a.state.Phase == game.PhaseCharSelect || a.state.Phase == game.PhaseLoading) {
			if a.creating {
				a.drawCreation(width, height)
			} else {
				a.drawWorld(a.selectWorld(a.state.Faction.Faction == 1), selectEye, selectTarget, width, height)
			}
		}
	default:
		return fmt.Errorf("DX11 screen %d is not yet supported by the experimental backend", a.screen)
	}
	a.drawInterface(width, height)
	return errors.Join(a.assets.RenderError(), a.scene3d.DX11Error(), a.sprites.DX11Error())
}
