package app

import (
	"fmt"
	"math"
	"path"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/mapgeometry"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

const LayoutObjectLadders = 20

func IsLayoutObjectTool(kind int) bool {
	return kind >= 11 && kind <= 18 || kind == LayoutObjectLadders
}

func (a *App) visitLayoutObjects(visit func(int, layoutRegion)) {
	w := a.wv.world.WLD
	eye := a.wv.cameraEye
	show := func(i int, name string, pos render.V3) {
		delta := pos.Sub(eye)
		if i != a.editorRegionIndex && delta[0]*delta[0]+delta[2]*delta[2] > 120*120 {
			return
		}
		if i == a.editorRegionIndex {
			name = fmt.Sprintf("%d · %s", i, name)
		} else {
			name = ""
		}
		visit(i, layoutRegion{center: pos.Add(render.V3{0, .65, 0}), radius: .9, sphere: true, label: name})
	}
	switch a.editorRegionKind {
	case 17:
		for i, entry := range w.Manis {
			show(i, layoutFileName(w.Buildings.Assets, entry.Building), render.V3(entry.Pos))
		}
	case 18:
		for i, entry := range w.Dungeons.Instances {
			show(i, layoutFileName(w.Dungeons.Assets, entry.Asset), render.V3(entry.Pos))
		}
	case LayoutObjectLadders:
		for i, entry := range w.Objects.Instances {
			show(i, layoutFileName(w.Objects.Assets, entry.Asset), render.V3(entry.Pos))
		}
	default:
		group := [...]world.Group{w.Shapes, w.Buildings, w.Trees, w.Grass, w.VaniA, w.VaniB}[a.editorRegionKind-11]
		for i, entry := range group.Instances {
			show(i, layoutFileName(group.Assets, entry.Asset), render.V3(entry.Pos))
		}
	}
	for _, point := range a.editorObjectPoints {
		visit(a.editorRegionIndex, layoutRegion{center: point.Add(render.V3{0, .45, 0}), radius: .55, sphere: true})
	}
	if a.editorPortalBox != nil {
		visit(a.editorRegionIndex, layoutRegion{box: *a.editorPortalBox, label: "Placement"})
	}
}

func layoutObjectOffset(index, count int, radius float64) (float32, float32) {
	angle := float64(index) * (math.Pi * (3 - math.Sqrt(5)))
	distance := radius * math.Sqrt((float64(index)+.5)/float64(count))
	s, c := math.Sincos(angle)
	return float32(c * distance), float32(s * distance)
}

// LayoutObjectPoints reprojects each offset onto the map surface. A group
// stays atomic when an offset would fall outside the field or over a void.
func (a *App) LayoutObjectPoints(points []render.V3, anchor render.V3, count int, radius float64, height float32) []render.V3 {
	w := a.wv.world
	points = points[:0]
	if count == 1 {
		return append(points, anchor.Add(render.V3{0, height, 0}))
	}
	for i := range count {
		dx, dz := layoutObjectOffset(i, count, radius)
		point := anchor.Add(render.V3{dx, 0, dz})
		if w.WLD.Dungeon {
			hit, ok := w.RayFloor(point.Add(render.V3{0, 2, 0}), render.V3{0, -1, 0}, 10)
			if !ok {
				return points[:0]
			}
			point = hit
		} else {
			size := float32(w.WLD.MapSize)
			if point[0] < 0 || point[2] < 0 || point[0] > size || point[2] > size {
				return points[:0]
			}
			point[1] = w.Height(point[0], point[2])
		}
		point[1] += height
		points = append(points, point)
	}
	return points
}

func (a *App) SetLayoutObjectPoints(points []render.V3) {
	a.editorObjectPoints = points
}

func (a *App) LoadLayoutObjectPreview(kind int, name, animation string) error {
	a.editorObjectVani.Close()
	a.editorObjectDungeon.Close()
	a.editorObjectDungeon = nil
	a.editorObjectVani, a.editorObjectModel, a.editorObjectMani = nil, nil, world.Mani{}
	a.editorObjectHidden = scene.IsHiddenBox(name)
	if !IsLayoutObjectTool(kind) || name == "" {
		return nil
	}
	name = path.Base(strings.ReplaceAll(name, `\`, "/"))
	if kind == 18 {
		if !strings.EqualFold(path.Ext(name), ".dg") {
			return fmt.Errorf("invalid DG filename")
		}
		preview, err := a.assets.BuildLayoutDungeonPreview(name)
		a.editorObjectDungeon = preview
		return err
	}
	if kind == 15 || kind == 16 {
		if !strings.EqualFold(path.Ext(name), ".vani") {
			return fmt.Errorf("invalid VANI filename")
		}
		preview, err := a.assets.BuildLayoutVaniPreview("Entity/VAni/" + name)
		a.editorObjectVani = preview
		return err
	}
	if !strings.EqualFold(path.Ext(name), ".smod") {
		return fmt.Errorf("invalid model filename")
	}
	dir := "Building"
	if kind == LayoutObjectLadders {
		dir = "Object"
	} else if kind != 17 {
		dir = [...]string{"Shape", "Building", "Tree", "Grass"}[kind-11]
	} else if animation != "" {
		animation = path.Base(strings.ReplaceAll(animation, `\`, "/"))
		raw, err := a.assets.Arc.ReadFile("Entity/Mani/" + animation)
		if err != nil {
			return err
		}
		a.editorObjectMani, err = world.ParseMani(raw)
		if err != nil {
			return err
		}
	}
	model, err := a.assets.SMOD("Entity/" + dir + "/" + name)
	a.editorObjectModel = model
	return err
}

func (a *App) SetLayoutObjectTransforms(points []render.V3, forward, up render.V3, yaw float64, stagger bool) {
	a.editorObjectTransforms = a.editorObjectTransforms[:0]
	if a.editorObjectModel == nil && a.editorObjectVani == nil && a.editorObjectDungeon == nil {
		return
	}
	for i, p := range points {
		angle := LayoutPlacementYaw(i, yaw, stagger)
		a.editorObjectTransforms = append(a.editorObjectTransforms,
			render.Basis(p, RotateLayoutYaw(forward, angle), RotateLayoutYaw(up, angle)))
	}
}

func LayoutPlacementYaw(index int, yaw float64, stagger bool) float64 {
	if stagger {
		yaw += float64(index) * (180 * (3 - math.Sqrt(5)))
	}
	return math.Mod(yaw, 360)
}

func RotateLayoutYaw(vector render.V3, degrees float64) render.V3 {
	sin, cos := math.Sincos(degrees * math.Pi / 180)
	return render.V3{float32(cos)*vector[0] + float32(sin)*vector[2], vector[1],
		float32(cos)*vector[2] - float32(sin)*vector[0]}
}

func (a *App) drawLayoutObjectPreview() {
	if a.scene3d.ClipPlane != [4]float32{} {
		return
	}
	if a.editorObjectDungeon != nil {
		a.editorObjectDungeon.Draw(a.scene3d, a.editorObjectTransforms)
		return
	}
	if a.editorObjectVani != nil {
		a.editorObjectVani.Draw(a.scene3d, a.editorObjectTransforms, a.clock)
		return
	}
	if a.editorObjectModel == nil {
		return
	}
	for _, transform := range a.editorObjectTransforms {
		transform = scene.LayoutManiTransform(transform, a.editorObjectMani, a.clock)
		for _, part := range a.editorObjectModel.Parts {
			a.scene3d.DrawVisibleWorldModel(part.Mesh, part.Tex, transform, render.NativeWorldAlphaRef(part.Alpha))
		}
	}
}

// appendLadderFace marks the forward face and draws an arrow pointing toward
// the approach side so the orientation is visible even from an oblique angle.
func appendLadderFace(vertices []render.DebugLineVertex, transform render.M4, low, high render.V3) []render.DebugLineVertex {
	inst := world.Instance{Pos: world.Vec3(transform[12:15]), Fwd: world.Vec3(transform[8:11]), Up: world.Vec3(transform[4:7])}
	ladder, ok := mapgeometry.LadderFromBounds(inst, world.Vec3(low), world.Vec3(high))
	if !ok {
		return vertices
	}
	normal := render.V3(ladder.Normal)
	right := render.V3{normal[2], 0, -normal[0]}.Scale(ladder.Width)
	offset := normal.Scale((high[2]-low[2])/2 + .08)
	bottom, top := render.V3(ladder.Bottom).Add(offset), render.V3(ladder.Top).Add(offset)
	color := [4]float32{.15, 1, .28, 1}
	line := func(start, end render.V3) {
		vertices = append(vertices, render.DebugLineVertex{Position: start, Color: color},
			render.DebugLineVertex{Position: end, Color: color})
	}
	line(bottom.Sub(right), top.Sub(right))
	line(bottom.Add(right), top.Add(right))
	for i := range 5 {
		center := bottom.Add(top.Sub(bottom).Scale(float32(i) / 4))
		line(center.Sub(right), center.Add(right))
	}
	center := bottom.Add(top.Sub(bottom).Scale(.5))
	tip := center.Add(normal.Scale(1.2))
	back := tip.Sub(normal.Scale(.35))
	line(center, tip)
	line(tip, back.Add(right.Norm().Scale(.25)))
	line(tip, back.Sub(right.Norm().Scale(.25)))
	return vertices
}
