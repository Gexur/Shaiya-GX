package scene

import (
	"math"
	"reflect"
	"slices"

	"github.com/Spelunkern/Shaiya-GX/internal/collision"
	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/mapgeometry"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// LoadWorldLayout loads an editor draft using the asset stem of its target map.
func LoadWorldLayout(a *Assets, stem string, raw []byte, masks map[string][]byte) (*World, error) {
	data, err := world.ParseWLD(raw)
	if err != nil {
		return nil, err
	}
	if data.Dungeon {
		if data.Layout == "" {
			return &World{WLD: data}, nil
		}
		w, err := buildDungeon(a, data)
		if err == nil && len(w.dgColliders) > 0 {
			w.collision = collision.NewIndex()
			mapgeometry.Visit(w.dgColliders, mapgeometry.Identity(), w.collision.Add)
		}
		return w, err
	}
	w, err := buildStreamedField(a, stem, data)
	if err != nil {
		return nil, err
	}
	w.previewMasks = masks
	w.ensurePreviewTerrain(w.stream.assets)
	return w, err
}

func (w *World) ensurePreviewTerrain(assets *Assets) {
	if len(w.WLD.Layers) != 0 || w.previewTerrain != nil {
		return
	}
	w.previewTerrain = assets.uploadTexture(img.Texture{RGBA: &img.RGBA{W: 2, H: 2, Pix: []byte{
		108, 116, 125, 255, 132, 140, 149, 255, 132, 140, 149, 255, 108, 116, 125, 255,
	}}}, false)
	w.previewTerrain.SetWrap(true)
}

// DungeonPreviewEye places the camera above a floor triangle. Render batch
// bounds can enclose multiple rooms or empty space between them.
func (w *World) DungeonPreviewEye() render.V3 {
	if len(w.dg) == 0 {
		return render.V3{0, 4, 0}
	}
	lo, hi := w.dg[0].minimum, w.dg[0].maximum
	for _, part := range w.dg[1:] {
		for axis := range 3 {
			lo[axis] = min(lo[axis], part.minimum[axis])
			hi[axis] = max(hi[axis], part.maximum[axis])
		}
	}
	center := lo.Add(hi).Scale(.5)
	anchor := center
	if len(w.WLD.NPCs) != 0 {
		anchor = render.V3(w.WLD.NPCs[0].Position)
	}
	best := float32(math.Inf(1))
	eye := center
	for _, mesh := range w.dgColliders {
		for _, face := range mesh.Faces {
			if int(face[0]) >= len(mesh.Vertices) || int(face[1]) >= len(mesh.Vertices) || int(face[2]) >= len(mesh.Vertices) {
				continue
			}
			a, b, c := render.V3(mesh.Vertices[face[0]]), render.V3(mesh.Vertices[face[1]]), render.V3(mesh.Vertices[face[2]])
			normal := b.Sub(a).Cross(c.Sub(a))
			if normal[1] <= 0 || normal[1] < normal.Len()*.5 {
				continue
			}
			feet := a.Add(b).Add(c).Scale(1.0 / 3)
			delta := feet.Sub(anchor)
			score := delta.Dot(delta)
			if score < best {
				best, eye = score, feet
			}
		}
	}
	eye[1] += 1.65
	return eye
}

// PickTerrainPoint finds the first terrain crossing in front of the editor camera.
func (w *World) PickTerrainPoint(eye, ray render.V3) (render.V3, bool) {
	if w.side < 2 {
		return render.V3{}, false
	}
	size := float32(w.WLD.MapSize)
	// Sample at a fraction of the native spacing, then refine the crossing.
	previous := float32(0)
	above := false
	for distance := float32(0); distance <= 2000; distance += w.step / 4 {
		p := eye.Add(ray.Scale(distance))
		if p[0] < 0 || p[2] < 0 || p[0] > size || p[2] > size {
			above = false
			continue
		}
		if p[1] > w.Height(p[0], p[2]) {
			previous, above = distance, true
			continue
		}
		if !above {
			continue
		}
		for range 10 {
			mid := (previous + distance) / 2
			p = eye.Add(ray.Scale(mid))
			if p[1] > w.Height(p[0], p[2]) {
				previous = mid
			} else {
				distance = mid
			}
		}
		return eye.Add(ray.Scale(distance)), true
	}
	return render.V3{}, false
}

func (w *World) PickTerrainSample(eye, ray render.V3) (int, int, bool) {
	point, ok := w.PickTerrainPoint(eye, ray)
	if !ok {
		return 0, 0, false
	}
	x, z := point[0]/w.step, point[2]/w.step
	if !w.terrainFan {
		return int(math.Round(float64(x))), int(math.Round(float64(z))), true
	}
	// Fan vertices occupy two lattices. Choose the nearest authored vertex.
	cornerX := math.Round(float64(x)/4) * 4
	cornerZ := math.Round(float64(z)/4) * 4
	centerX := max(2, min(float64(w.side-3), math.Floor(float64(x)/4)*4+2))
	centerZ := max(2, min(float64(w.side-3), math.Floor(float64(z)/4)*4+2))
	if math.Hypot(float64(x)-centerX, float64(z)-centerZ) < math.Hypot(float64(x)-cornerX, float64(z)-cornerZ) {
		return int(centerX), int(centerZ), true
	}
	return int(cornerX), int(cornerZ), true
}

// UpdateLayoutEnvironment applies environment and metadata edits without replacing geometry,
// resetting map animation, or restarting the stream. Other edits need a reload.
func (w *World) UpdateLayoutEnvironment(assets *Assets, raw []byte, masks map[string][]byte) (bool, error) {
	layout, err := world.ParseWLD(raw)
	if err != nil {
		return false, err
	}
	before, after := *w.WLD, *layout
	updateObjects := false
	if w.stream != nil && w.stream.loader == nil {
		updateObjects = !reflect.DeepEqual(before.Shapes, after.Shapes) ||
			!reflect.DeepEqual(before.Buildings, after.Buildings) ||
			!reflect.DeepEqual(before.Trees, after.Trees) ||
			!reflect.DeepEqual(before.Grass, after.Grass) ||
			!reflect.DeepEqual(before.VaniA, after.VaniA) ||
			!reflect.DeepEqual(before.VaniB, after.VaniB) ||
			!slices.Equal(before.ManiAssets, after.ManiAssets) || !slices.Equal(before.Manis, after.Manis)
		after.Shapes, after.Buildings, after.Trees, after.Grass = before.Shapes, before.Buildings, before.Trees, before.Grass
		after.VaniA, after.VaniB, after.ManiAssets, after.Manis = before.VaniA, before.VaniB, before.ManiAssets, before.Manis
	}
	after.Sky, after.CloudA, after.CloudB = before.Sky, before.CloudA, before.CloudB
	after.FogColor, after.FogStart, after.FogEnd = before.FogColor, before.FogStart, before.FogEnd
	if !layout.Dungeon {
		after.Layout = before.Layout
		if w.stream != nil && w.stream.loader == nil {
			after.Heights, after.TextureMap, after.Layers = before.Heights, before.TextureMap, before.Layers
		}
	}
	after.SoundAssets, after.Sounds, after.SoundZones = before.SoundAssets, before.Sounds, before.SoundZones
	after.MusicAssets, after.MusicZones = before.MusicAssets, before.MusicZones
	after.NamedAreas, after.Portals, after.NPCs = before.NamedAreas, before.Portals, before.NPCs
	after.EffectFile, after.Effects = before.EffectFile, before.Effects
	if !reflect.DeepEqual(before, after) {
		return false, nil
	}
	if layout.Sky != before.Sky || layout.CloudA != before.CloudA || layout.CloudB != before.CloudB {
		if w.Sky != nil {
			w.Sky.Dome.Delete()
			w.Sky.quad.Delete()
			w.Sky = nil
		}
		if !layout.Dungeon || layout.Sky != "" || layout.CloudA != "" || layout.CloudB != "" {
			if w.stream != nil {
				assets = w.stream.assets
			}
			w.Sky = LoadSky(assets, layout)
		}
	}
	w.setFog(layout)
	w.WLD = layout
	if updateObjects {
		w.stream.updateLayoutObjects()
	}
	if layout.EffectFile != before.EffectFile || !slices.Equal(layout.Effects, before.Effects) {
		w.updateMapEffects(assets)
	}
	if w.stream != nil && w.stream.loader == nil {
		w.updatePreviewTerrain(&before, masks)
	}
	if !layout.Dungeon && layout.Layout != before.Layout {
		if w.water != nil {
			w.water.Delete()
		}
		w.water = loadWater(assets, w)
	}
	return true, nil
}

// MoveLayoutCamera keeps the preview camera inside dungeon walls and floors.
func (w *World) MoveLayoutCamera(eye, delta render.V3) render.V3 {
	if w.collision == nil || delta == (render.V3{}) {
		return eye.Add(delta)
	}
	pose, _ := collision.Move(collisionVec(eye), collisionVec(delta), w.collision.Visit)
	return renderVec(pose)
}

// LayoutAudioListener represents the player position below the free camera.
// The game evaluates WLD sound volumes from the actor's feet, not camera height.
func (w *World) LayoutAudioListener(eye render.V3) render.V3 {
	if w.HasTerrain() && eye[0] >= 0 && eye[2] >= 0 && eye[0] <= float32(w.WLD.MapSize) && eye[2] <= float32(w.WLD.MapSize) {
		ground := w.Height(eye[0], eye[2])
		if w.HasWater() && eye[1] >= waterSurfaceY && ground < waterSurfaceY {
			ground = waterSurfaceY
		}
		eye[1] = ground
	} else if w.WLD.Dungeon {
		if floor, ok := w.RayFloor(eye, render.V3{0, -1, 0}, 42); ok {
			eye[1] = floor[1]
		}
	}
	return eye
}

func (s *fieldStream) updateLayoutObjects() {
	clear(s.index)
	clear(s.objects)
	s.objects, s.global = s.objects[:0], s.global[:0]
	s.indexObjects()
	s.indexResources()
	s.indexAvailableCells()
	if len(s.world.mapBatch.Transforms) != 0 {
		s.world.prepareMapTransforms()
	}
	s.loadCellObjects(s.global)
	for key, cell := range s.cells {
		cell.objects = s.index[key]
		s.loadCellObjects(cell.objects)
	}
	// Refresh draw entries and visibility on the next UpdateVisible. Terrain
	// cells and mesh batches can stay resident because their geometry is unchanged.
	s.planned = false
}
