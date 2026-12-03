package app

import (
	"log"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// Editor-only presentation of the invisible collision boxes.
var (
	hiddenBoxFill = [4]float32{1, .25, .85, .11}
	hiddenBoxEdge = [4]float32{1, .45, .9, .8}
)

// visitHiddenBoxes covers the placed boxes and the ones being placed.
func (a *App) visitHiddenBoxes(visit func(*scene.HiddenBox, render.M4)) {
	a.wv.world.VisitHiddenBoxes(visit)
	if a.editorObjectHidden && a.editorObjectModel != nil {
		box := a.assets.HiddenBox(a.editorObjectModel)
		for _, transform := range a.editorObjectTransforms {
			visit(box, transform)
		}
	}
}

func (a *App) drawHiddenBoxes() {
	a.visitHiddenBoxes(func(box *scene.HiddenBox, transform render.M4) {
		for _, mesh := range box.Meshes {
			a.scene3d.DrawTinted(mesh, a.white, transform, hiddenBoxFill, true, false)
		}
	})
}

func (a *App) drawHiddenBoxEdges() {
	vertices := a.hiddenBoxVertices[:0]
	a.visitHiddenBoxes(func(box *scene.HiddenBox, transform render.M4) {
		vertices = appendBoxEdges(vertices, transform, box.Min, box.Max, hiddenBoxEdge)
	})
	a.hiddenBoxVertices = vertices
	if len(vertices) == 0 {
		return
	}
	if a.collisionLines == nil {
		lines, err := a.scene3d.NewDebugLines()
		if err != nil {
			log.Printf("collision box overlay: %v", err)
			return
		}
		a.collisionLines = lines
	}
	a.collisionLines.Draw(a.scene3d, vertices)
}

// appendBoxEdges adds the twelve edges of a model's bounds placed in the map.
func appendBoxEdges(vertices []render.DebugLineVertex, m render.M4, lo, hi render.V3, color [4]float32) []render.DebugLineVertex {
	corner := func(bits int) render.V3 {
		p := lo
		for axis := range 3 {
			if bits&(1<<axis) != 0 {
				p[axis] = hi[axis]
			}
		}
		var out render.V3
		for axis := range 3 {
			out[axis] = p[0]*m[axis] + p[1]*m[4+axis] + p[2]*m[8+axis] + m[12+axis]
		}
		return out
	}
	for bits := range 8 {
		for axis := range 3 {
			if bits&(1<<axis) == 0 {
				vertices = append(vertices, render.DebugLineVertex{Position: corner(bits), Color: color},
					render.DebugLineVertex{Position: corner(bits | 1<<axis), Color: color})
			}
		}
	}
	return vertices
}
