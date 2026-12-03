package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"log"
)

// Own Shadows: the local character always casts the projected silhouette.
// Other actors are handled by drawOtherShadows (blob_shadows.go).
func (a *App) selfShadowActor() *scene.Character {
	if !a.clientSettings().Shadows || a.state.Self.Concealed {
		return nil
	}
	v := a.wv
	if v == nil || v.self == nil || v.world == nil || !v.world.HasShadowReceivers() {
		return nil
	}
	c := v.self
	position := render.V3{c.World[12], c.World[13], c.World[14]}
	// Skip a detached camera beyond the local shadow range.
	if c.Hidden || c.CorpseFade >= 1 || position.Sub(v.eye).Len() > 50 {
		return nil
	}
	return c
}

func (a *App) drawSelfShadow() {
	if a.scene3d.UsesDX11() {
		return
	}
	c := a.selfShadowActor()
	if c == nil {
		return
	}
	v, s := a.wv, a.scene3d
	if s.UsesVulkan() && s.ClipPlane != [4]float32{} {
		if !v.reflectedShadowAttempted {
			v.reflectedShadowAttempted = true
			var err error
			v.reflectedShadow, err = s.NewShadowMap()
			if err != nil {
				log.Printf("reflected actor shadow: %v", err)
			}
		}
		if v.reflectedShadow != nil {
			c.DrawShadow(v.reflectedShadow, a.skinner, s, v.world)
		}
	} else if shadow := a.shadowMap(); shadow != nil {
		c.DrawShadow(shadow, a.skinner, s, v.world)
	}
}
