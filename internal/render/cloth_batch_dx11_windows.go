package render

import (
	"fmt"
	"slices"

	"github.com/Spelunkern/Shaiya-GX/internal/render/dx11"
)

func newDX11ClothBatch(device *dx11.Device, serial []dx11.Instance) (
	draw func(*Scene3D, [][4]float32, []clothGroup) error,
	closeAtlas func(),
) {
	atlas := dx11MapAtlas{offsets: make(map[*dx11.Mesh]mapMeshOffsets)}
	var pending []dx11.MapVertex
	var placements []dx11.Instance
	var textures [dx11.MaxMapTextures]*dx11.Texture
	limit := device.MapPlacementLimit()
	draw = func(s *Scene3D, poses [][4]float32, groups []clothGroup) error {
		if err := device.SetClothPositions(poses); err != nil {
			return err
		}
		if !device.CanCompactMap() {
			return drawDX11ClothGroups(device, s, groups, serial)
		}
		materials := textures[:0]
		var indices, maxIndices int
		state := s.dx11State(Identity(), Identity(), s.Ambient, false, true)
		flush := func() error {
			if len(placements) == 0 {
				return nil
			}
			err := device.DrawMapPlacements(&atlas.MapAtlas, indices, maxIndices, dx11.MeshStyle{
				Scene: nativeDX11Scene(state), Instances: placements, MapTextures: materials, MapCloth: true,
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
			mesh, ok := group.material.mesh.alternate.(*dx11.Mesh)
			if !ok {
				return fmt.Errorf("DX11 cloak draw requires a DX11 mesh")
			}
			material := dx11Texture(group.material.texture)
			base, count, scratch, err := atlas.include(device, mesh, pending)
			pending = scratch
			if err != nil {
				return err
			}
			if material == nil || count == 0 {
				if err := flush(); err != nil {
					return err
				}
				if err := drawDX11ClothGroups(device, s, groups[i:i+1], serial); err != nil {
					return err
				}
				continue
			}
			for _, placement := range group.placements {
				slot := slices.Index(materials, material)
				if len(placements) == limit || indices+count > dx11.MaxMapIndices ||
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
				view := placement.View
				placements = append(placements, dx11.Instance{
					Transform: placement.Projection, World: placement.World,
					Palette:   [4]int32{placement.Offsets[0], 0, 0, base.topology | int32(slot)<<20},
					ViewDepth: [4]float32{view[2], view[6], view[10], view[14]},
					Tint:      [4]float32{.5, float32(count), float32(indices), float32(base.vertices)},
				})
				indices += count
				maxIndices = max(maxIndices, count)
			}
		}
		return flush()
	}
	return draw, atlas.Close
}
