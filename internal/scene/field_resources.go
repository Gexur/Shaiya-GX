package scene

import (
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func (s *fieldStream) loadMaterial(sx, sz int) Section {
	return s.world.loadTerrainMaterial(s.assets, s.stem, sx, sz)
}

func (w *World) loadTerrainLayerBlocks(a *Assets) {
	if side, blocks := w.WLD.TerrainLayerBlocks(); side > 0 {
		if a.alternate != nil {
			pixels := make([]byte, len(blocks)*4)
			for i, bits := range blocks {
				pixels[i*4] = bits
			}
			w.terrainLayerBlocks = a.uploadTexture(img.Texture{RGBA: &img.RGBA{W: side, H: side, Pix: pixels}}, false)
		} else if a.vulkan == nil {
			w.terrainLayerBlocks = render.UploadTerrainLayerBlocks(side, blocks)
		} else {
			texture, err := render.UploadVulkanTerrainLayerBlocks(a.vulkan.device, side, blocks)
			if err != nil && a.vulkan.err == nil {
				a.vulkan.err = err
			}
			w.terrainLayerBlocks = texture
		}
	}
}

// TerrainSectionAssetStem is shared by the terrain material loaders.
func TerrainSectionAssetStem(stem string, x, z int) string {
	return fmt.Sprintf("world/Field/%s/%s_%d%d", stem, stem, z, x)
}

func (w *World) loadTerrainMaterial(a *Assets, stem string, sx, sz int) Section {
	field := TerrainSectionAssetStem(stem, sx, sz)
	sec := Section{LayerBlocks: w.terrainLayerBlocks}
	for i, l := range w.WLD.Layers {
		var tile *render.Texture
		if strings.TrimSpace(l.Texture) != "" {
			tile = a.worldTexture("Terrain/Detail/" + DDSName(path.Base(l.Texture)))
			if tile != nil {
				tile.SetWrap(true)
			}
		}
		file := fmt.Sprintf("%s_A%d.dds", field, i)
		mask := w.fieldTexture(a, file)
		sec.Layers = append(sec.Layers, TerrainLayer{Tile: tile, TileSize: l.TileSize, Mask: mask})
	}
	if w.previewTerrain != nil && len(w.WLD.Layers) == 0 {
		sec.Layers = append(sec.Layers, TerrainLayer{Tile: w.previewTerrain, Mask: w.previewTerrain, TileSize: 8})
	}
	sec.Lightmap = w.fieldTexture(a, field+"_L.dds")
	return sec
}

func (w *World) fieldTexture(a *Assets, file string) *render.Texture {
	raw := w.previewMasks[strings.ToLower(path.Base(file))]
	if raw == nil {
		return a.optionalTexture(file)
	}
	key := "editor-mask:" + file
	if existing := a.textures[key]; existing != nil {
		return existing
	}
	decoded, err := img.Decode(raw)
	if err != nil {
		return nil
	}
	texture := a.uploadTexture(decoded, true)
	a.textures[key] = texture
	return texture
}

// Detached GPU resources are safe to destroy after the current frame's
// streaming work. Submitted frames retain their own Vulkan references.
func (s *fieldStream) retire(resource interface{ Delete() }) {
	if s.loader != nil {
		s.retirements = append(s.retirements, resource)
	} else {
		resource.Delete()
	}
}

func (s *fieldStream) retireMesh(mesh *render.Mesh) { s.retire(mesh) }

func (s *fieldStream) drainRetirements(deadline time.Time) {
	for count := 0; len(s.retirements) > 0; count++ {
		if !deadline.IsZero() && len(s.retirements) <= 2048 && (count >= 32 || !time.Now().Before(deadline)) {
			break
		}
		s.retirements[0].Delete()
		s.retirements[0] = nil
		s.retirements = s.retirements[1:]
	}
	if len(s.retirements) == 0 {
		s.retirements = nil
	}
}

// trim keeps only resources reachable from resident cells (plus the sky).
// It runs after a residency change, never while issuing draw calls.
func (s *fieldStream) trim() {
	clear(s.objectMarks)
	for _, id := range s.global {
		s.objectMarks[id] = true
	}
	sections := map[int]bool{}
	for _, c := range s.cells {
		for _, id := range c.objects {
			s.objectMarks[id] = true
		}
		for _, p := range c.parts {
			sections[p.section] = true
		}
	}
	s.drawObjects = s.drawObjects[:0]
	clear(s.resourceMarks)
	for id, marked := range s.objectMarks {
		if marked {
			s.drawObjects = append(s.drawObjects, id)
			s.resourceMarks[s.objects[id].resourceID] = true
		}
	}
	if s.loader != nil {
		for k := range s.loader.pinned {
			if k.kind != fieldTexture {
				if id, ok := s.resourceIndex[k.file]; ok {
					s.resourceMarks[id] = true
				}
			}
		}
	}
	for file, m := range s.assets.models {
		if s.resourceAlive(file) {
			continue
		}
		if m != nil {
			m.releaseMeshes(s.retireMesh)
		}
		delete(s.assets.models, file)
		delete(s.batches, modelBatchKey{file: file})
		delete(s.batches, modelBatchKey{file: file, mani: true})
	}
	for file, v := range s.vanis {
		if !s.resourceAlive(file) {
			if v != nil {
				v.releaseMeshes(s.retireMesh)
			}
			delete(s.vanis, file)
		}
	}
	for id := range s.materials {
		if !sections[id] {
			delete(s.materials, id)
		}
	}
	used := map[*render.Texture]bool{}
	keep := func(t *render.Texture) {
		if t != nil {
			used[t] = true
		}
	}
	if sky := s.world.Sky; sky != nil {
		keep(sky.DomeTex)
		keep(sky.Overcast)
		for _, t := range sky.Clouds {
			keep(t)
		}
	}
	for _, m := range s.assets.models {
		if m != nil {
			for _, p := range m.Parts {
				keep(p.Tex)
			}
		}
	}
	for _, v := range s.vanis {
		if v != nil {
			for _, part := range v.parts {
				keep(part.texture)
			}
		}
	}
	for _, p := range s.world.dg {
		keep(p.tex)
		keep(p.lightmap)
	}
	for _, sec := range s.materials {
		keep(sec.Lightmap)
		for _, l := range sec.Layers {
			keep(l.Tile)
			keep(l.Mask)
		}
	}
	if s.loader != nil {
		for k := range s.loader.pinned {
			if k.kind == fieldTexture {
				keep(s.assets.textures["world:"+k.file])
			}
		}
	}
	for file, t := range s.assets.textures {
		if s.loader != nil && strings.HasPrefix(file, "world:") && s.loader.pinned[fieldAssetKey{fieldTexture, strings.TrimPrefix(file, "world:")}] {
			continue
		}
		if t != nil && used[t] {
			continue
		}
		if t != nil {
			s.retire(t)
		}
		delete(s.assets.textures, file)
	}
	s.prepareDrawEntries()
}

// prepareDrawEntries resolves resources and static bounds once per residency
// change. Rendering does not hash asset paths or sort model keys per placement.
func (s *fieldStream) prepareDrawEntries() {
	if s.batches == nil {
		s.batches = map[modelBatchKey]*fieldModelBatch{}
	}
	clear(s.drawEntries)
	clear(s.modelBatches)
	s.drawEntries = s.drawEntries[:0]
	s.modelBatches = s.modelBatches[:0]
	s.batchPreparation++
	s.world.clearBlendedVANI()
	// Both cameras use the authored transforms until residency changes.
	vaniBatch := &s.world.vaniBatch
	vaniBatch.Transforms = vaniBatch.Transforms[:0]
	if s.resourceIndex == nil || s.resourceObjectCount != len(s.objects) {
		s.indexResources()
	}
	for i := range s.resources {
		resource := &s.resources[i]
		resource.model, resource.vani = s.assets.models[resource.file], s.vanis[resource.file]
		if resource.model == nil {
			resource.batches = [2]*fieldModelBatch{}
		}
		if resource.model != nil {
			for pass := range 2 {
				key := modelBatchKey{file: resource.file, mani: pass == 1}
				batch := s.batches[key]
				if batch == nil {
					batch = &fieldModelBatch{key: key}
					s.batches[key] = batch
				}
				batch.model = resource.model
				resource.batches[pass] = batch
			}
		}
	}
	for _, id := range s.drawObjects {
		o := &s.objects[id]
		entry := fieldDrawEntry{object: o, placement: uint32(len(s.world.Objects) + 1 + id)}
		resource := &s.resources[o.resourceID]
		if o.vani {
			entry.vani = resource.vani
			if entry.vani == nil {
				continue
			}
			entry.center, entry.radius = transformPoint(o.center, o.world), o.radius*o.scale
			if o.blendedVani {
				entry.placement = uint32(len(vaniBatch.Transforms))
				vaniBatch.Transforms = append(vaniBatch.Transforms, o.world)
			}
		} else {
			m := resource.model
			if m == nil {
				continue
			}
			pass := 0
			if o.mani {
				pass = 1
			}
			batch := resource.batches[pass]
			entry.batch = batch
			if o.rotor != nil {
				batch.dynamic = true
			}
			if !o.drawBoundsValid {
				o.drawCenter = transformPoint(m.center, o.world)
				o.drawRadius = m.radius * o.scale
				o.drawBoundsValid = true
			}
			entry.center, entry.radius = o.drawCenter, o.drawRadius
			if batch.prepared != s.batchPreparation {
				batch.prepared = s.batchPreparation
				batch.opaque, batch.blended = false, false
				s.modelBatches = append(s.modelBatches, batch)
			}
			if o.detailClass == 1 && o.rotor == nil {
				batch.blended = true
				// WLD Grass is drawn with VANI-B, blended and sorted (0x44a6xx).
				entry.blended = uint32(len(vaniBatch.Transforms))
				vaniBatch.Transforms = append(vaniBatch.Transforms, o.world)
			} else {
				batch.opaque = true
			}
		}
		s.drawEntries = append(s.drawEntries, entry)
	}
	s.world.vaniResidentCount = len(vaniBatch.Transforms)
	s.prepareSectors()
	slices.SortFunc(s.modelBatches, func(a, b *fieldModelBatch) int {
		if a.key.mani != b.key.mani {
			if a.key.mani {
				return -1
			}
			return 1
		}
		return strings.Compare(a.key.file, b.key.file)
	})
	s.planFieldWarmup()
}

func (s *fieldStream) planFieldWarmup() {
	clear(s.warmGeometry)
	s.warmGeometry = s.warmGeometry[:0]
	s.warmNext, s.coreWarmEntry, s.coreWarmPart = 0, 0, 0
	if s.loader == nil || s.assets.vulkan == nil {
		return
	}
	// The frustum can turn faster than a frame can pack the newly visible
	// meshes. Fill the same pages during quieter frames, using resident parts.
	seen := make(map[fieldWarmMesh]bool)
	for _, batch := range s.modelBatches {
		for i := range batch.model.Parts {
			part := &batch.model.Parts[i]
			for lod := range 3 {
				mesh := part.meshAtLOD(lod)
				for _, blended := range []bool{false, true} {
					if blended && !batch.blended || !blended && (!batch.opaque || batch.dynamic) {
						continue
					}
					entry := fieldWarmMesh{mesh, blended}
					if mesh != nil && !seen[entry] {
						seen[entry] = true
						s.warmGeometry = append(s.warmGeometry, entry)
					}
				}
			}
		}
	}
}

func (w *World) warmCoreFieldMeshes(s *render.Scene3D) {
	stream := w.stream
	batch := &w.mapBatch
	if stream.loader == nil || len(batch.Transforms) == 0 {
		return
	}
	batch.BeginCoreMapWarmup()
	for range 32 {
		if stream.coreWarmEntry >= len(stream.drawEntries) {
			break
		}
		entry := &stream.drawEntries[stream.coreWarmEntry]
		if entry.batch != nil && !entry.batch.dynamic && entry.object.detailClass != 1 {
			parts := entry.batch.model.Parts
			for stream.coreWarmPart < len(parts) {
				part := &parts[stream.coreWarmPart]
				alpha := render.NativeWorldAlphaRef(entry.batch.key.mani)
				if !batch.WarmCoreMapPlacement(s, part.meshAtLOD(0), part.Tex, entry.placement, alpha) {
					return
				}
				stream.coreWarmPart++
			}
		}
		stream.coreWarmEntry++
		stream.coreWarmPart = 0
	}
}

func (w *World) warmFieldMeshes(s *render.Scene3D) {
	stream := w.stream
	limit := min(stream.warmNext+32, len(stream.warmGeometry))
	for stream.warmNext < limit {
		entry := stream.warmGeometry[stream.warmNext]
		batch := &w.mapBatch
		if entry.blended {
			batch = &w.vaniBatch
		}
		if !batch.WarmFieldMesh(s, entry.mesh) {
			break
		}
		stream.warmNext++
	}
}

func (s *fieldStream) draw(r *render.Scene3D) int {
	return s.drawWithClipCulling(r, true)
}

func (s *fieldStream) drawWithClipCulling(r *render.Scene3D, clipCulling bool) int {
	beforeTerrain := render.DrawCalls()
	frustum := render.ViewFrustum(r.View, r.VisibilityProjection())
	for _, batch := range s.terrainBatches {
		batch.ranges = batch.ranges[:0]
	}
	s.visibleTerrain = s.visibleTerrain[:0]
	for _, key := range s.order {
		if c := s.cells[key]; c != nil {
			for _, p := range c.parts {
				if (!clipCulling || render.ClipBoxVisible(r.ClipPlane, p.minimum, p.maximum)) && frustum.SphereVisible(p.center, p.radius) && !r.OccludedBox(p.minimum, p.maximum) {
					if batch := s.terrainBatches[p.batch]; batch != nil {
						if len(batch.ranges) == 0 {
							s.visibleTerrain = append(s.visibleTerrain, batch)
						}
						batch.ranges = append(batch.ranges, p.rangeInBatch)
					}
				}
			}
		}
	}
	for _, batch := range s.visibleTerrain {
		drawTerrainBatch(r, batch)
	}

	terrainDraws := render.DrawCalls() - beforeTerrain
	s.lodInstances, s.submittedTriangles, s.detailCulled = 0, 0, 0
	for _, batch := range s.modelBatches {
		for i := range 3 {
			batch.placements[i] = batch.placements[i][:0]
			batch.worlds[i] = batch.worlds[i][:0]
		}
	}
	for _, asset := range s.vanis {
		if asset != nil {
			asset.worlds = asset.worlds[:0]
		}
	}
	s.updateSectors(r, frustum, clipCulling)
	occlusion := r.ActiveOcclusion()
	clock := s.world.DynamicTime()
	if cap(s.visibility) < len(s.drawEntries) {
		s.visibility = make([]fieldVisibility, len(s.drawEntries))
	}
	s.visibility = s.visibility[:len(s.drawEntries)]
	parallelMap(len(s.drawEntries), func(lo, hi int) {
		for i := lo; i < hi; i++ {
			visible := &s.visibility[i]
			entry := &s.drawEntries[i]
			visible.state = 0
			if !s.disableSectors && !s.drawSectors[entry.sector].visible {
				continue
			}
			visible.state = 1
			o := entry.object
			center, radius := entry.center, entry.radius
			if o.rotor != nil {
				visible.transform = o.rotor.transform(clock)
				center = transformPoint(entry.batch.model.center, visible.transform)
			}
			if clipCulling && !render.ClipSphereVisible(r.ClipPlane, center, radius) ||
				!frustum.SphereVisible(center, radius) || occlusion.SphereHidden(center, radius) {
				continue
			}
			if entry.vani == nil {
				visible.lod = uint8(entry.chooseLOD(r, center, radius))
			}
			visible.state = 3
		}
	})
	packed := len(s.world.mapBatch.Transforms) != 0
	saveLOD := r.StaticObjectLOD && !r.Shadow && r.ClipPlane == [4]float32{}
	for i, v := range s.visibility {
		if v.state == 0 {
			continue
		}
		s.objectTests++
		if v.state == 2 {
			s.detailCulled++
		}
		if v.state != 3 {
			continue
		}
		e := &s.drawEntries[i]
		transform := e.object.world
		if e.object.rotor != nil {
			transform = v.transform
		}
		if e.vani != nil {
			if e.object.blendedVani {
				if !r.Shadow {
					s.world.queueIndexedVANI(r, e.vani, e.placement, e.center)
				}
			} else {
				e.vani.worlds = append(e.vani.worlds, transform)
			}
			continue
		}
		level := int(v.lod)
		if saveLOD {
			e.object.drawLOD = level
		}
		if e.object.detailClass == 1 && e.object.rotor == nil {
			if !r.Shadow {
				s.world.queueBlendedModel(r, e.batch.model, level, e.blended, e.center)
			}
			continue
		}
		if level != 0 {
			s.lodInstances++
		}
		if packed && !e.batch.dynamic {
			e.batch.placements[level] = append(e.batch.placements[level], e.placement)
		} else {
			e.batch.worlds[level] = append(e.batch.worlds[level], transform)
		}
	}
	s.drawModelBatches(r)
	for _, asset := range s.vanis {
		if asset != nil {
			asset.draw(r, s.world.elapsed)
		}
	}
	return terrainDraws
}

// Both paths maintain the model, LOD and material order. Animated placements
// flush the immutable queue before using their current world matrix.
func (s *fieldStream) drawModelBatches(r *render.Scene3D) {
	packed := &s.world.mapBatch
	for _, batch := range s.modelBatches {
		alpha := render.NativeWorldAlphaRef(batch.key.mani)
		for level, ids := range batch.placements {
			worlds := batch.worlds[level]
			count := len(ids) + len(worlds)
			if count == 0 {
				continue
			}
			first := 0
			if len(ids) != 0 {
				first = packed.Placements(ids)
			} else {
				packed.Draw(r)
				if len(worlds) > 1 {
					r.SetInstances(worlds)
				}
			}
			for i := range batch.model.Parts {
				p := &batch.model.Parts[i]
				mesh := p.meshAtLOD(level)
				s.submittedTriangles += int(mesh.Count) / 3 * count
				if len(ids) != 0 {
					if count != 1 || !r.WorldMeshHidden(mesh, packed.Transforms[ids[0]]) {
						packed.Add(mesh, p.Tex, nil, alpha, first, count)
					}
				} else if count == 1 {
					r.DrawWorldModel(mesh, p.Tex, worlds[0], alpha)
				} else {
					r.DrawWorldInstanced(mesh, p.Tex, alpha)
				}
			}
		}
	}
	packed.Draw(r)
}

// Close releases the field's owned resources. Eager menu/dungeon worlds keep
// their existing shared caches; they are not streaming worlds.
func (w *World) Close() {
	if w == nil {
		return
	}
	w.previewTerrain.Delete()
	w.previewTerrain = nil
	w.releaseShared()
	w.collision = nil
	w.physics = nil
	w.movingColliders = nil
	for _, section := range w.Sections {
		section.Mesh.Delete()
	}
	w.Sections = nil
	w.terrainLayerBlocks.Delete()
	w.terrainLayerBlocks = nil
	if w.water != nil {
		w.water.Delete()
		w.water = nil
	}
	for _, v := range w.vanis {
		v.close()
	}
	w.vanis = nil
	w.blendedVani = nil
	w.visibleBlendedVani = nil
	w.vaniBlendIDs = nil
	w.vaniBlendOrder = nil
	w.vaniResidentCount = 0
	if w.mapFX != nil {
		w.mapFX.close()
		w.mapFX = nil
	}
	for _, p := range w.dg {
		p.mesh.Delete()
	}
	w.dg = nil
	w.dgOrder = nil
	w.dungeonOccluders = nil
	w.mapBatch.Delete()
	w.vaniBatch.Delete()
	w.dungeonPlan = dungeonDrawPlan{}
	w.occlusion = nil
	if w.Sky != nil {
		w.Sky.Dome.Delete()
		w.Sky.quad.Delete()
		w.Sky = nil
	}
	if w.stream == nil {
		return
	}
	s := w.stream
	s.assets.meshPool.Close()
	s.drainRetirements(time.Time{})
	if s.loader != nil {
		s.loader.close()
		for _, state := range s.loader.states {
			state.discardUpload(func(mesh *render.Mesh) { mesh.Delete() })
		}
	}
	for _, v := range s.vanis {
		if v != nil {
			v.close()
		}
	}
	for _, batch := range s.terrainBatches {
		batch.mesh.Delete()
	}
	for _, m := range s.assets.models {
		if m != nil {
			m.delete()
		}
	}

	for _, t := range s.assets.textures {
		if t != nil {
			t.Delete()
		}
	}
	w.stream = nil
}
