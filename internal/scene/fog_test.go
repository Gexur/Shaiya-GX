package scene

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func TestDungeonFog(t *testing.T) {
	grey := [3]float32{128, 128, 128}
	for name, c := range map[string]struct {
		layout world.WLD
		color  float32
		low    [2]float32
	}{
		"plain":    {world.WLD{Dungeon: true, FogColor: grey, FogStart: 150, FogEnd: 200}, 0, [2]float32{}},
		"sky":      {world.WLD{Dungeon: true, Sky: "a", FogColor: grey}, 128, [2]float32{150, 200}},
		"authored": {world.WLD{Dungeon: true, Sky: "a", FogColor: grey, FogStart: 200, FogEnd: 300}, 128, [2]float32{100, 150}},
		"field":    {world.WLD{FogColor: grey, FogStart: 200, FogEnd: 300}, 128, [2]float32{100, 150}},
	} {
		w := &World{WLD: &c.layout}
		w.setFog(&c.layout)
		start, end := w.FogRange(0, .5)
		want := render.V3{c.color, c.color, c.color}.Scale(1.0 / 255)
		if w.FogColor != want || [2]float32{start, end} != c.low {
			t.Errorf("%s: fog %v %v-%v", name, w.FogColor, start, end)
		}
	}
}
