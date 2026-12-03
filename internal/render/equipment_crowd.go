package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

type equipmentRange struct {
	mesh         *Mesh
	texture      *Texture
	first, count int
	alphaRef     float32
}

// EquipmentCrowd packs opaque weapons and shields while retaining their
// existing depth, lighting, face culling and alpha-test state.
type EquipmentCrowd struct {
	geometry   vulkan.StreamedMapGeometry
	page       *vulkan.MapGeometry
	draws      []vulkan.MapBatchDraw
	instances  []vulkan.MeshInstance
	coreWorlds []M4
	coreRanges []equipmentRange
	coreBatch  MapBatch
}

func (b *EquipmentCrowd) Queue(s *Scene3D, mesh *Mesh, texture *Texture, worlds []M4, alphaRef float32) bool {
	if s.UsesOpenGL33() || s.UsesDX11() && s.dx11PackedGeometry && !s.Shadow {
		if mesh == nil || mesh.Count == 0 || len(worlds) == 0 {
			return false
		}
		b.coreRanges = append(b.coreRanges, equipmentRange{mesh, texture, len(b.coreWorlds), len(worlds), alphaRef})
		b.coreWorlds = append(b.coreWorlds, worlds...)
		return true
	}
	if !s.UsesVulkan() || s.vulkanFrame.Device().MapBatchLimit() < 2 ||
		mesh == nil || mesh.vulkan == nil || (alphaRef != -1 && alphaRef != .5) || len(worlds) == 0 {
		return false
	}
	material, ok := s.vulkanMaterial([8]*Texture{texture})
	if !ok {
		return false
	}
	b.geometry.Crowd = true
	page, packed, ok := s.vulkanMapPackingFrame.IncludeStreamedCrowdMesh(&b.geometry, mesh.vulkan, 24<<20, 12<<20, s.LimitCrowdUploads)
	if !ok {
		return false
	}
	if page != b.page || len(b.draws) == s.vulkanFrame.Device().MapBatchLimit() {
		b.Draw(s)
	}
	b.page = page
	b.draws = append(b.draws, vulkan.MapBatchDraw{
		Range: packed, First: len(b.instances), Count: len(worlds), EquipmentCut: alphaRef == .5,
		Texture: vulkan.MapBatchTexture{Image: material.Textures[0], Repeat: material.Repeat[0], NearestMip: material.NearestMip[0]},
	})
	for _, world := range worlds {
		view := s.modelView(world)
		b.instances = append(b.instances, vulkan.MeshInstance{
			Model: world, ModelView: view, ModelViewProjection: view.Mul(s.projection),
		})
	}
	return true
}

func (b *EquipmentCrowd) Draw(s *Scene3D) {
	if len(b.coreRanges) > 0 {
		if s.UsesDX11() {
			b.drawDX11(s)
		} else {
			b.drawCore(s)
		}
	}
	if len(b.draws) == 0 {
		return
	}
	style := vulkanSceneStyle{lit: true, cullBack: true}
	raster := s.vulkanDrawRaster(style)
	raster.EquipmentBatch = true
	uniforms := s.vulkanUniforms(Identity(), Identity(), Identity(), style, raster.DepthTest)
	s.vulkanFrame.AddMapBatch(b.page, b.draws, b.instances, uniforms, raster)
	drawCalls++
	clear(b.draws)
	b.draws, b.instances = b.draws[:0], b.instances[:0]
}

func (b *EquipmentCrowd) drawDX11(s *Scene3D) {
	packed := &b.coreBatch
	packed.packedEquipment = true
	packed.Transforms = b.coreWorlds
	for _, item := range b.coreRanges {
		first := len(packed.visible)
		for i := range item.count {
			packed.visible = append(packed.visible, uint32(item.first+i))
		}
		packed.Add(item.mesh, item.texture, nil, item.alphaRef, first, item.count)
	}
	packed.Draw(s)
	packed.Transforms = nil
	clear(b.coreRanges)
	b.coreWorlds, b.coreRanges = b.coreWorlds[:0], b.coreRanges[:0]
}

// Keep instancing for repeated gear. A run of distinct items worn by
// one actor each can share an indexed multi-draw without expanding instances.
func (b *EquipmentCrowd) drawCore(s *Scene3D) {
	packed := &b.coreBatch
	packed.packedEquipment = true
	if packed.packed.vertices.used > 3<<20 {
		packed.packed.trim()
	}
	packed.Transforms = b.coreWorlds
	uploaded := false
	for start := 0; start < len(b.coreRanges); {
		end := start
		for end < len(b.coreRanges) && b.coreRanges[end].count == 1 {
			end++
		}
		if end-start >= 4 {
			for _, item := range b.coreRanges[start:end] {
				first := len(packed.visible)
				packed.visible = append(packed.visible, uint32(item.first))
				packed.Add(item.mesh, item.texture, nil, item.alphaRef, first, 1)
			}
			drawn := packed.drawPacked(s, false)
			clear(packed.draws)
			packed.draws, packed.visible = packed.draws[:0], packed.visible[:0]
			if drawn {
				start = end
				continue
			}
		}
		end = max(end, start+1)
		for end < len(b.coreRanges) && !equipmentCanPack(b.coreRanges[end:]) {
			end++
		}
		if !uploaded {
			s.SetInstances(b.coreWorlds)
			uploaded = true
		}
		gl.Uniform1i(s.uInstanced, 1)
		gl.Uniform1i(s.uMode, 0)
		gl.Uniform1i(s.uLit, 1)
		s.blend(false)
		beginModelFaces(true)
		var alpha float32
		var texture *Texture
		for i, draw := range b.coreRanges[start:end] {
			if i == 0 || alpha != draw.alphaRef {
				alpha = draw.alphaRef
				gl.Uniform1f(s.uRef, alpha)
			}
			if i == 0 || texture != draw.texture {
				texture = draw.texture
				bindDiffuse(texture)
			}
			s.drawInstanceRange(draw.mesh, draw.first, draw.count)
		}
		endModelFaces(true)
		start = end
	}
	packed.Transforms = nil
	clear(b.coreRanges)
	b.coreWorlds, b.coreRanges = b.coreWorlds[:0], b.coreRanges[:0]
}

func equipmentCanPack(items []equipmentRange) bool {
	return len(items) >= 4 && items[0].count == 1 && items[1].count == 1 && items[2].count == 1 && items[3].count == 1
}

func (b *EquipmentCrowd) Delete() {
	b.coreBatch.Delete()
	b.geometry.Close()
	*b = EquipmentCrowd{}
}

func (b *EquipmentCrowd) TrimVulkanGeometry() { b.geometry.Trim() }
