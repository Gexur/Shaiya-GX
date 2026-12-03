package scene

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func TestDungeonGrassUsesTranslucentPass(t *testing.T) {
	m := &Model{Parts: []Part{{Mesh: &render.Mesh{}}}}
	w := &World{Objects: []Instance{
		{Model: m, World: render.Identity()},
		{Model: m, World: render.Identity(), Blended: true},
	}}
	w.prepareMapBatch()
	if len(w.dungeonPlan.entries) != 1 || len(w.dungeonPlan.blended) != 1 {
		t.Fatalf("plan has %d opaque and %d blended entries", len(w.dungeonPlan.entries), len(w.dungeonPlan.blended))
	}
	s := &render.Scene3D{View: render.Identity()}
	w.queueDungeonBlended(s, render.Frustum{})
	if len(w.visibleBlendedVani) != 1 {
		t.Fatal("grass was not queued for blending")
	}
	w.clearBlendedVANI()
	s.Shadow = true
	w.queueDungeonBlended(s, render.Frustum{})
	if len(w.visibleBlendedVani) != 0 {
		t.Fatal("grass cast a shadow")
	}
}
