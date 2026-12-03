package scene

import (
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// viewFog holds Game.exe's fog range for each visual distance (0x408160).
var viewFog = [...][2]float32{{150, 200}, {200, 300}, {200, 400}}

func (w *World) setFog(layout *world.WLD) {
	w.FogColor, w.FogStart, w.FogEnd = render.V3{}, 0, 0
	if !layout.Dungeon || layout.HasDungeonFog() {
		w.FogColor = render.V3(layout.FogColor).Scale(1.0 / 255)
		w.FogStart, w.FogEnd = layout.FogStart, layout.FogEnd
	} else if layout.HasSkyFog() {
		w.FogColor = render.V3(layout.FogColor).Scale(1.0 / 255)
		w.FogStart, w.FogEnd = viewFog[2][0], viewFog[2][1]
	}
}

// FogRange returns the fog distances for a visual distance setting.
func (w *World) FogRange(visualDistance int, scale float32) (start, end float32) {
	if w.WLD != nil && w.WLD.HasSkyFog() {
		fog := viewFog[visualDistance]
		return fog[0], fog[1]
	}
	return w.FogStart * scale, w.FogEnd * scale
}
