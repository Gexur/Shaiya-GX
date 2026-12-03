package render

import (
	"slices"

	"github.com/Spelunkern/Shaiya-GX/internal/render/dx11"
)

type dx11MapAtlas struct {
	dx11.MapAtlas
	vertices []dx11.MapVertex
	offsets  map[*dx11.Mesh]int32
}

// newDX11MapBatch keeps the transparent queue in submission order. Each
// packed vertex references its original placement and material on the GPU.
func newDX11MapBatch(device *dx11.Device) func(*Scene3D, *MapBatch) error {
	var indices []uint32
	var placements []dx11.Instance
	var materials []*Texture
	var textures [8]*dx11.Texture
	return func(s *Scene3D, b *MapBatch) error {
		const atlasLimit, indexLimit = 1 << 20, dx11.MaxMapIndices
		atlas, _ := b.dx11Geometry.(*dx11MapAtlas)
		if atlas == nil {
			atlas = &dx11MapAtlas{offsets: make(map[*dx11.Mesh]int32)}
			b.dx11Geometry = atlas
		}
		// Keep offsets stable for the life of the world. Only newly visible
		// source meshes trigger an upload of the packed vertex buffer.
		start := len(atlas.vertices)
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
			geometry, _ := source.MapGeometry()
			if len(geometry) == 0 || len(atlas.vertices)+len(geometry) > atlasLimit {
				continue
			}
			atlas.offsets[source] = int32(len(atlas.vertices))
			atlas.vertices = append(atlas.vertices, geometry...)
		}
		if len(atlas.vertices) != start {
			if err := device.UploadMapAtlas(&atlas.MapAtlas, atlas.vertices); err != nil {
				return err
			}
		}
		defer func() {
			clear(materials)
			materials = materials[:0]
			clear(textures[:])
			indices, placements = indices[:0], placements[:0]
		}()
		flush := func() error {
			if len(indices) == 0 {
				return nil
			}
			state := s.dx11State(Identity(), Identity(), s.Ambient, true, true)
			err := device.DrawMapIndices(&atlas.MapAtlas, indices, dx11.MeshStyle{
				Scene: nativeDX11Scene(state), Instances: placements,
				MapTextures: textures[:len(materials)], AlphaRef: -1, Blend: true,
				Tint: [4]float32{1, 1, 1, 1},
			})
			if err == nil {
				drawCalls++
			}
			clear(materials)
			indices, placements, materials = indices[:0], placements[:0], materials[:0]
			return err
		}
		for _, draw := range b.draws {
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
				b.drawSerialTranslucentOne(s, draw)
				if s.dx11Error != nil {
					return s.dx11Error
				}
				continue
			}
			var sampler, lit int32
			if draw.tex.repeat {
				sampler |= 1
			}
			if draw.tex.dx11World && !draw.tex.vulkanBlendMips {
				sampler |= 2
			}
			if !draw.unlit {
				lit = 1
			}
			for _, id := range b.visible[draw.first : draw.first+draw.count] {
				slot := slices.Index(materials, draw.tex)
				if len(placements) == dx11.MaxInstances ||
					len(indices)+len(topology) > indexLimit ||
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
				// High bits select a placement. Low bits stay local to its mesh.
				placement := uint32(len(placements)) << 24
				for _, index := range topology {
					indices = append(indices, placement|index)
				}
				world := b.Transforms[id]
				view := s.modelView(world)
				placements = append(placements, dx11.Instance{
					Transform: view.Mul(s.projection), World: world, Palette: [4]int32{base, int32(slot) | sampler<<3, lit},
					ViewDepth: [4]float32{view[2], view[6], view[10], view[14]}, Tint: [4]float32{1, 1, 1, 1},
				})
			}
		}
		return flush()
	}
}
