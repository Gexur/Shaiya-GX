package render

import (
	"slices"

	"github.com/Spelunkern/Shaiya-GX/internal/render/dx11"
)

func newDX11Effects(device *dx11.Device) (
	queue func(*Scene3D, *Mesh, *Texture, []M4, [][4]float32, int32, int32, bool) bool,
	flush func(*Scene3D),
	closeAtlas func(),
) {
	if !device.CanCompactMap() {
		return nil, nil, nil
	}
	atlas := dx11MapAtlas{offsets: make(map[*dx11.Mesh]mapMeshOffsets)}
	var pending []dx11.MapVertex
	var placements []dx11.Instance
	var textures [dx11.MaxMapTextures]*dx11.Texture
	var materials []*dx11.Texture
	var indices, maxIndices int
	var currentSource, currentDestination int32
	placementLimit := device.MapPlacementLimit()

	flush = func(s *Scene3D) {
		if len(placements) == 0 {
			return
		}
		if s.dx11Error == nil {
			state := s.dx11State(Identity(), Identity(), s.Ambient, false, false)
			s.dx11Error = device.DrawMapPlacements(&atlas.MapAtlas, indices, maxIndices, dx11.MeshStyle{
				Scene: nativeDX11Scene(state), Instances: placements, MapTextures: materials, MapEffects: true,
				EffectBlend: true, EffectSource: currentSource, EffectDestination: currentDestination,
			})
			if s.dx11Error == nil {
				drawCalls++
			}
		}
		clear(materials)
		materials, placements = textures[:0], placements[:0]
		indices, maxIndices = 0, 0
	}
	materials = textures[:0]
	queue = func(s *Scene3D, mesh *Mesh, texture *Texture, worlds []M4, colors [][4]float32, source, destination int32, repeat bool) bool {
		native, ok := mesh.alternate.(*dx11.Mesh)
		material := dx11Texture(texture)
		if !ok || material == nil || s.dx11Sky || s.Shadow {
			return false
		}
		base, indexCount, scratch, err := atlas.include(device, native, pending)
		pending = scratch
		if err != nil {
			s.dx11Error = err
			return true
		}
		if indexCount == 0 {
			return false
		}
		if source != currentSource || destination != currentDestination {
			flush(s)
			currentSource, currentDestination = source, destination
		}
		var sampler int32
		if repeat {
			sampler = 1
		}
		for i, world := range worlds {
			slot := slices.Index(materials, material)
			if len(placements) == placementLimit || indices+indexCount > dx11.MaxMapIndices ||
				slot < 0 && len(materials) == len(textures) {
				flush(s)
				slot = -1
			}
			if slot < 0 {
				slot = len(materials)
				materials = append(materials, material)
			}
			placements = append(placements, dx11.Instance{
				Transform: s.modelView(world).Mul(s.projection), World: world, ViewDepth: colors[i],
				Palette: [4]int32{base.vertices, int32(slot) | sampler<<4, 0, base.topology},
				Tint:    [4]float32{0, float32(indexCount), float32(indices), 0},
			})
			indices += indexCount
			maxIndices = max(maxIndices, indexCount)
		}
		return true
	}
	return queue, flush, atlas.Close
}
