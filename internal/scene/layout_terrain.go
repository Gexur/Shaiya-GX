package scene

import (
	"bytes"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/clientlog"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type terrainEditBounds struct{ minX, minZ, maxX, maxZ int }

func (b terrainEditBounds) overlaps(part *cellPart) bool {
	return b.minX <= part.x+part.nx && b.minZ <= part.z+part.nz && b.maxX >= part.x && b.maxZ >= part.z
}

func (w *World) updatePreviewHeights(previous []uint16) terrainEditBounds {
	bounds := terrainEditBounds{w.side, w.side, -1, -1}
	for i, value := range w.WLD.Heights {
		if value != previous[i] {
			w.heights[i] = (float32(value) - 10000) / 50
			w.coarse = nil
			x, z := i%w.side, i/w.side
			bounds.minX, bounds.maxX = min(bounds.minX, x), max(bounds.maxX, x)
			bounds.minZ, bounds.maxZ = min(bounds.minZ, z), max(bounds.maxZ, z)
		}
	}
	if w.terrainFan && bounds.maxX >= 0 {
		// Edited corners also affect the fan on the other side of a tile boundary.
		bounds.minX, bounds.minZ = max(0, bounds.minX-4), max(0, bounds.minZ-4)
		bounds.maxX, bounds.maxZ = min(w.side-1, bounds.maxX+4), min(w.side-1, bounds.maxZ+4)
		for z := bounds.minZ; z <= bounds.maxZ; z++ {
			for x := bounds.minX; x <= bounds.maxX; x++ {
				if x%4 == z%4 && x%2 == 0 {
					continue
				}
				w.heights[z*w.side+x] = terrainFanHeight(w.heights, w.side, float32(x), float32(z))
			}
		}
	}
	return bounds
}

func (w *World) updatePreviewTerrain(before *world.WLD, masks map[string][]byte) {
	s := w.stream
	bounds := w.updatePreviewHeights(before.Heights)
	controlsChanged := !bytes.Equal(before.TextureMap, w.WLD.TextureMap)
	layersChanged := !slices.Equal(before.Layers, w.WLD.Layers)
	var retiredBlocks *render.Texture
	if controlsChanged {
		retiredBlocks = w.terrainLayerBlocks
		w.terrainLayerBlocks = nil
		w.loadTerrainLayerBlocks(s.assets)
	}
	w.ensurePreviewTerrain(w.stream.assets)
	n := w.sectionsPerSide()
	dirtyMaterials := map[int]bool{}
	var retiredMasks []*render.Texture
	for z := range n {
		for x := range n {
			section := z*n + x
			for slot := range max(len(before.Layers), len(w.WLD.Layers)) {
				file := fmt.Sprintf("world/Field/%s/%s_%d%d_A%d.dds", s.stem, s.stem, z, x, slot)
				name := strings.ToLower(path.Base(file))
				if bytes.Equal(w.previewMasks[name], masks[name]) {
					continue
				}
				key := "editor-mask:" + file
				retiredMasks = append(retiredMasks, s.assets.textures[key])
				delete(s.assets.textures, key)
				dirtyMaterials[section] = true
			}
			lightmap := fmt.Sprintf("world/Field/%s/%s_%d%d_L.dds", s.stem, s.stem, z, x)
			name := strings.ToLower(path.Base(lightmap))
			if !bytes.Equal(w.previewMasks[name], masks[name]) {
				key := "editor-mask:" + lightmap
				retiredMasks = append(retiredMasks, s.assets.textures[key])
				delete(s.assets.textures, key)
				dirtyMaterials[section] = true
			}
			if layersChanged || controlsChanged {
				dirtyMaterials[section] = true
			}
		}
	}
	w.previewMasks = masks
	for section := range s.materials {
		if dirtyMaterials[section] {
			s.materials[section] = s.loadMaterial(section%n, section/n)
		}
	}
	dirtyGeometry := map[terrainBatchKey]bool{}
	for _, cell := range s.cells {
		for i := range cell.parts {
			part := &cell.parts[i]
			if dirtyMaterials[part.section] {
				part.terrain = s.materials[part.section]
				if batch := s.terrainBatches[part.batch]; batch != nil {
					batch.material = part.terrain
				}
			}
			if bounds.overlaps(part) {
				w.refreshTerrainPartBounds(part)
				dirtyGeometry[part.batch] = true
			}
		}
	}
	for key := range dirtyGeometry {
		if batch := s.terrainBatches[key]; batch != nil {
			batch.mesh.Delete()
			delete(s.terrainBatches, key)
		}
	}
	s.rebuildTerrainBatches(dirtyGeometry)
	retiredBlocks.Delete()
	for _, mask := range retiredMasks {
		mask.Delete()
	}
	if bounds.maxX >= 0 && w.water != nil {
		w.water.indexTerrain(w)
	}
	if bounds.maxX >= 0 || len(dirtyMaterials) != 0 {
		s.revision++
		clientlog.Debugf("terrain edit retained scene (%d mesh batches, %d material sections)", len(dirtyGeometry), len(dirtyMaterials))
	}
}
