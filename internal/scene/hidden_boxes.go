package scene

import (
	"path"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// IsHiddenBox reports a collision box by name. Their native texture is fully
// transparent, so the game never shows them and an editor has to.
func IsHiddenBox(file string) bool {
	name := strings.ToLower(path.Base(strings.ReplaceAll(file, `\`, "/")))
	for _, prefix := range []string{"cbox", "c_box"} {
		if strings.HasPrefix(name, prefix) || strings.Contains(name, "_"+prefix) {
			return true
		}
	}
	return false
}

// VisitHiddenBoxes calls visit for every placed collision box.
func (w *World) VisitHiddenBoxes(visit func(*Model, render.M4)) {
	if w == nil || w.stream == nil {
		return
	}
	for _, object := range w.stream.objects {
		if object.vani || !IsHiddenBox(object.file) {
			continue
		}
		if model, err := w.stream.assets.SMOD(object.file); err == nil && model != nil {
			visit(model, object.world)
		}
	}
}
