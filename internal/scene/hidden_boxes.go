package scene

import (
	"path"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// IsHiddenBox reports a collision box by name. Their native texture is fully
// transparent, so the game never shows them and an editor has to.
func IsHiddenBox(file string) bool {
	name := strings.ToLower(path.Base(strings.ReplaceAll(file, `\`, "/")))
	if name == "box_c.smod" { // untextured marker with a wall-sized collider
		return true
	}
	for _, prefix := range []string{"cbox", "c_box"} {
		if strings.HasPrefix(name, prefix) || strings.Contains(name, "_"+prefix) {
			return true
		}
	}
	return false
}

// HiddenBox is the volume that blocks the player, in model space.
type HiddenBox struct {
	Meshes   []*render.Mesh
	Min, Max render.V3
}

// hiddenBox builds the drawable form of a model's collision meshes. The visual
// mesh is not used: Box_C's is a small marker far from its wall.
func (s *Assets) hiddenBox(m *Model) *HiddenBox {
	if m.hidden != nil {
		return m.hidden
	}
	box := &HiddenBox{}
	first := true
	for _, c := range m.colliders {
		mesh := world.SMODMesh{Faces: c.Faces}
		for _, p := range c.Vertices {
			mesh.Vertices = append(mesh.Vertices, world.Vertex{Pos: p})
			for axis := range 3 {
				if first {
					box.Min, box.Max, first = render.V3(p), render.V3(p), false
				}
				box.Min[axis], box.Max[axis] = min(box.Min[axis], p[axis]), max(box.Max[axis], p[axis])
			}
		}
		if vertices, indices := StaticMeshGeometry(mesh); len(indices) > 0 {
			box.Meshes = append(box.Meshes, s.newMesh(vertices, indices))
		}
	}
	m.hidden = box
	return box
}

// HiddenBox returns the collision volume of a preview model.
func (s *Assets) HiddenBox(m *Model) *HiddenBox { return s.hiddenBox(m) }

// VisitHiddenBoxes calls visit for every placed collision box.
func (w *World) VisitHiddenBoxes(visit func(*HiddenBox, render.M4)) {
	if w == nil || w.stream == nil {
		return
	}
	for _, object := range w.stream.objects {
		if object.vani || !IsHiddenBox(object.file) {
			continue
		}
		if model, err := w.stream.assets.SMOD(object.file); err == nil && model != nil {
			visit(w.stream.assets.hiddenBox(model), object.world)
		}
	}
}
