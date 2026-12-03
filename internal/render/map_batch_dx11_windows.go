package render

import (
	"slices"

	"github.com/Spelunkern/Shaiya-GX/internal/render/dx11"
)

type dx11MapAtlas struct {
	dx11.MapAtlas
	vertexCount int
	offsets     map[*dx11.Mesh]mapMeshOffsets
}

type mapMeshOffsets struct {
	vertices, topology int32
}

// newDX11MapBatch keeps the transparent queue in submission order. Each
// packed vertex references its original placement and material on the GPU.
func newDX11MapBatch(device *dx11.Device) func(*Scene3D, *MapBatch, bool) error {
	var pending []dx11.MapVertex
	var indices []uint32
	compact := device.CanCompactMap()
	placementLimit := device.MapPlacementLimit()
	var placements []dx11.Instance
	var materials []*Texture
	var textures [dx11.MaxMapTextures]*dx11.Texture
	return func(s *Scene3D, b *MapBatch, translucent bool) error {
		if !compact && !translucent {
			b.drawSerial(s, b.draws)
			return s.dx11Error
		}
		const indexLimit = dx11.MaxMapIndices
		var indexCount, maxIndices int
		atlas, _ := b.dx11Geometry.(*dx11MapAtlas)
		if atlas == nil {
			atlas = &dx11MapAtlas{offsets: make(map[*dx11.Mesh]mapMeshOffsets)}
			b.dx11Geometry = atlas
		}
		// Keep offsets stable for the life of the world. Only newly visible
		// source meshes trigger an upload of the packed vertex buffer.
		pending = pending[:0]
		for _, draw := range b.draws {
			if draw.lightmap != nil {
				continue
			}
			source, ok := draw.mesh.alternate.(*dx11.Mesh)
			if !ok {
				continue
			}
			if _, exists := atlas.offsets[source]; exists {
				continue
			}
			geometry, topology := source.MapGeometry()
			packedCount := 0
			if compact {
				packedCount = (len(topology) + 7) / 8
			}
			if len(geometry) == 0 || atlas.vertexCount+len(pending)+len(geometry)+packedCount > dx11.MaxMapVertices {
				continue
			}
			offset := int32(atlas.vertexCount + len(pending))
			atlas.offsets[source] = mapMeshOffsets{offset, offset + int32(len(geometry))}
			if !compact {
				topology = nil
			}
			pending = appendMapGeometry(pending, geometry, topology)
		}
		if err := device.AppendMapAtlas(&atlas.MapAtlas, pending); err != nil {
			return err
		}
		atlas.vertexCount += len(pending)
		defer func() {
			clear(materials)
			materials = materials[:0]
			clear(textures[:])
			indices, placements = indices[:0], placements[:0]
		}()
		flush := func() error {
			if indexCount == 0 {
				return nil
			}
			state := s.dx11State(Identity(), Identity(), s.Ambient, true, true)
			style := dx11.MeshStyle{
				Scene: nativeDX11Scene(state), Instances: placements,
				MapTextures: textures[:len(materials)], AlphaRef: -1, Blend: translucent,
				Tint: [4]float32{1, 1, 1, 1},
			}
			var err error
			if compact {
				err = device.DrawMapPlacements(&atlas.MapAtlas, indexCount, maxIndices, style)
			} else {
				err = device.DrawMapIndices(&atlas.MapAtlas, indices, style)
			}
			if err == nil {
				drawCalls++
			}
			clear(materials)
			indices, placements, materials = indices[:0], placements[:0], materials[:0]
			indexCount, maxIndices = 0, 0
			return err
		}
		for i, draw := range b.draws {
			source, ok := draw.mesh.alternate.(*dx11.Mesh)
			var topology []uint32
			base, packed := atlas.offsets[source]
			if ok && packed {
				_, topology = source.MapGeometry()
			}
			texture := dx11Texture(draw.tex)
			if draw.lightmap != nil || len(topology) == 0 || texture == nil || len(topology) > indexLimit {
				if err := flush(); err != nil {
					return err
				}
				if translucent {
					b.drawSerialTranslucentOne(s, draw)
				} else if b.packedEquipment {
					b.fallback = b.fallback[:0]
					for _, id := range b.visible[draw.first : draw.first+draw.count] {
						b.fallback = append(b.fallback, b.Transforms[id])
					}
					s.SetInstances(b.fallback)
					s.DrawEquipmentInstanced(draw.mesh, draw.tex, draw.alpha)
				} else {
					b.drawSerial(s, b.draws[i:i+1])
				}
				if s.dx11Error != nil {
					return s.dx11Error
				}
				continue
			}
			var sampler, flags int32
			if draw.tex.repeat {
				sampler |= 1
			}
			if draw.tex.dx11World && !draw.tex.vulkanBlendMips {
				sampler |= 2
			}
			if !translucent || !draw.unlit {
				flags = 1
			}
			// Carry per-placement culling in the shader to preserve draw order
			// when one batch mixes one-sided and two-sided meshes.
			if !translucent && (draw.mesh.CullBack || b.packedEquipment) {
				flags |= 2
			}
			for _, id := range b.visible[draw.first : draw.first+draw.count] {
				slot := slices.Index(materials, draw.tex)
				if len(placements) == placementLimit ||
					indexCount+len(topology) > indexLimit ||
					slot < 0 && len(materials) == len(textures) {
					if err := flush(); err != nil {
						return err
					}
					slot = -1
				}
				if slot < 0 {
					slot = len(materials)
					materials = append(materials, draw.tex)
					textures[slot] = texture
				}
				if !compact {
					placement := uint32(len(placements)) << 24
					for _, index := range topology {
						indices = append(indices, placement|index)
					}
				}
				world := b.Transforms[id]
				view := s.modelView(world)
				// The map shaders use Palette and Tint for the resident
				// mesh offsets, material, alpha threshold and index span.
				placements = append(placements, dx11.Instance{
					Transform: view.Mul(s.projection), World: world, Palette: [4]int32{base.vertices, int32(slot) | sampler<<4, flags, base.topology},
					ViewDepth: [4]float32{view[2], view[6], view[10], view[14]}, Tint: [4]float32{draw.alpha, float32(len(topology)), float32(indexCount), 1},
				})
				indexCount += len(topology)
				maxIndices = max(maxIndices, len(topology))
			}
		}
		return flush()
	}
}

// Pack eight exactly representable topology indices in one atlas element.
func appendMapGeometry(pending, geometry []dx11.MapVertex, topology []uint32) []dx11.MapVertex {
	pending = append(pending, geometry...)
	for i := 0; i < len(topology); i += 8 {
		var packed dx11.MapVertex
		for j, index := range topology[i:min(i+8, len(topology))] {
			packed[j/4][j%4] = float32(index)
		}
		pending = append(pending, packed)
	}
	return pending
}

func (a *dx11MapAtlas) include(device *dx11.Device, mesh *dx11.Mesh, pending []dx11.MapVertex) (mapMeshOffsets, int, []dx11.MapVertex, error) {
	vertices, topology := mesh.MapGeometry()
	if len(topology) == 0 {
		return mapMeshOffsets{}, 0, pending, nil
	}
	if base, ok := a.offsets[mesh]; ok {
		return base, len(topology), pending, nil
	}
	count := len(vertices) + (len(topology)+7)/8
	if a.vertexCount+count > dx11.MaxMapVertices {
		return mapMeshOffsets{}, 0, pending, nil
	}
	base := mapMeshOffsets{int32(a.vertexCount), int32(a.vertexCount + len(vertices))}
	pending = appendMapGeometry(pending[:0], vertices, topology)
	if err := device.AppendMapAtlas(&a.MapAtlas, pending); err != nil {
		return mapMeshOffsets{}, 0, pending, err
	}
	a.offsets[mesh] = base
	a.vertexCount += count
	return base, len(topology), pending, nil
}
