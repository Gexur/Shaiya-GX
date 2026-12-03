package app

import (
	"log"

	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// drawMenuShadow casts the selection and creation actor's silhouette. The
// original scenes (0x464650, 0x469480) call the user shadow 0x410620
// regardless of the Shadow option, so this ignores the settings too. The
// creation floor has no receivers; it uses the original flat square.
func (a *App) drawMenuShadow(c *scene.Character, w *scene.World) {
	if c == nil || w == nil || a.scene3d.UsesDX11() {
		return
	}
	if !a.menuShadowAttempted {
		a.menuShadowAttempted = true
		var err error
		if a.menuShadow, err = a.scene3d.NewShadowMap(); err != nil {
			log.Printf("menu shadow: %v", err)
		}
	}
	if a.menuShadow == nil {
		return
	}
	if w.HasShadowReceivers() {
		c.DrawShadow(a.menuShadow, a.skinner, a.scene3d, w)
	} else {
		c.DrawShadowOnQuad(a.menuShadow, a.skinner, a.scene3d)
	}
}
