package render

import (
	"fmt"
	"slices"

	"github.com/Spelunkern/Shaiya-GX/internal/render/dx11"
)

func newDX11SkinBatches(device *dx11.Device, serial []dx11.Instance) (
	draw func(*Scene3D, []SkinGroup, []SkinInstance, float32) error,
	closeAtlas func(),
) {
	if !device.CanCompactMap() {
		return nil, nil
	}
	atlas := dx11MapAtlas{offsets: make(map[*dx11.Mesh]mapMeshOffsets)}
	var pending []dx11.MapVertex
	var placements []dx11.Instance
	var textures [dx11.MaxMapTextures]*dx11.Texture
	limit := device.MapPlacementLimit()
	draw = func(s *Scene3D, groups []SkinGroup, instances []SkinInstance, ambient float32) error {
		materials := textures[:0]
		var indices, maxIndices int
		state := s.dx11State(Identity(), Identity(), ambient, true, true)
		flush := func() error {
			if len(placements) == 0 {
				return nil
			}
			err := device.DrawMapPlacements(&atlas.MapAtlas, indices, maxIndices, dx11.MeshStyle{
				Scene: nativeDX11Scene(state), Instances: placements, MapTextures: materials, MapSkin: true,
			})
			clear(materials)
			materials, placements = textures[:0], placements[:0]
			indices, maxIndices = 0, 0
			if err == nil {
				drawCalls++
			}
			return err
		}
		defer func() {
			clear(materials)
			placements = placements[:0]
		}()
		for i, group := range groups {
			mesh, ok := group.Mesh.alternate.(*dx11.Mesh)
			if !ok {
				return fmt.Errorf("DX11 crowd draw requires a DX11 skin mesh")
			}
			material := dx11Texture(group.Texture)
			var base mapMeshOffsets
			var count int
			var err error
			// A handful of repeated meshes gets more reuse from hardware
			// instancing. Pack runs of diverse parts to reduce material draws.
			if material != nil && (len(groups) >= 24 || group.Count <= 32) {
				base, count, pending, err = atlas.include(device, mesh, pending)
			}
			if err != nil {
				return err
			}
			if material == nil || count == 0 {
				if err := flush(); err != nil {
					return err
				}
				if err := drawDX11SkinGroups(device, s, groups[i:i+1], instances, ambient, serial); err != nil {
					return err
				}
				continue
			}
			var flags int32
			if !group.TwoSided {
				flags |= 16
			}
			if group.Unlit {
				flags |= 32
			}
			for _, instance := range instances[group.First : group.First+group.Count] {
				slot := slices.Index(materials, material)
				if len(placements) == limit || indices+count > dx11.MaxSkinBatchIndices ||
					slot < 0 && len(materials) == len(textures) {
					if err := flush(); err != nil {
						return err
					}
					slot = -1
				}
				if slot < 0 {
					slot = len(materials)
					materials = append(materials, material)
				}
				v, palette := instance.View, instance.Palette
				// The atlas offset uses the low 20 bits. The other bits carry the material and raster flags.
				palette[3] = base.topology | (int32(slot)|flags)<<20
				placements = append(placements, dx11.Instance{
					Transform: instance.Projection, World: instance.World, Palette: palette,
					ViewDepth: [4]float32{v[2], v[6], v[10], v[14]},
					Tint:      [4]float32{group.AlphaRef, float32(count), float32(indices), float32(base.vertices)},
				})
				indices += count
				maxIndices = max(maxIndices, count)
			}
		}
		return flush()
	}
	return draw, atlas.Close
}
