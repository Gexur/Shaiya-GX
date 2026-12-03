package scene

import "github.com/Spelunkern/Shaiya-GX/internal/render"

const (
	minOccluderArea      = float32(.5) // twice the triangle's area
	maxModelOccluders    = 256
	terrainOccluderRange = 400
	objectOccluderRange  = 80
)

// coarseTerrain is a continuous surface that never rises above the drawn
// terrain: each vertex takes the lowest sample of every block touching it.
type coarseTerrain struct {
	block, side int
	heights     []float32
}

func (w *World) buildCoarseTerrain(block int) coarseTerrain {
	blocks := (w.side - 1) / block
	low := make([]float32, blocks*blocks)
	for z := range blocks {
		for x := range blocks {
			v := w.heights[z*block*w.side+x*block]
			for j := z * block; j <= (z+1)*block; j++ {
				for i := x * block; i <= (x+1)*block; i++ {
					v = min(v, w.heights[j*w.side+i])
				}
			}
			low[z*blocks+x] = v
		}
	}
	c := coarseTerrain{block, blocks + 1, make([]float32, (blocks+1)*(blocks+1))}
	for z := range c.side {
		for x := range c.side {
			v := float32(1e30)
			for j := max(0, z-1); j <= min(blocks-1, z); j++ {
				for i := max(0, x-1); i <= min(blocks-1, x); i++ {
					v = min(v, low[j*blocks+i])
				}
			}
			c.heights[z*c.side+x] = v - .05
		}
	}
	return c
}

// fieldOccluders draws resident terrain and nearby opaque static objects.
func (w *World) fieldOccluders(o *render.TerrainOcclusion, f render.Frustum, eye render.V3) {
	if w.coarse == nil {
		w.prepareCoarseTerrain() // invalidated by live terrain edits
	}
	o.Parallel(len(w.stream.order), 8, func(m *render.TerrainOcclusion, lo, hi int) {
		for _, key := range w.stream.order[lo:hi] {
			cell := w.stream.cells[key]
			if cell == nil {
				continue
			}
			for _, p := range cell.parts {
				if !f.BoxVisible(p.minimum, p.maximum) {
					continue
				}
				dx := max(p.minimum[0]-eye[0], eye[0]-p.maximum[0], 0)
				dz := max(p.minimum[2]-eye[2], eye[2]-p.maximum[2], 0)
				d := dx*dx + dz*dz
				c := &w.coarse[0]
				if d > terrainOccluderRange*terrainOccluderRange {
					continue
				}
				if d > 120*120 {
					c = &w.coarse[1]
				}
				step := w.step * float32(c.block)
				x0, x1 := int(p.minimum[0]/step+.01), min(c.side-1, int(p.maximum[0]/step+.01))
				z0, z1 := int(p.minimum[2]/step+.01), min(c.side-1, int(p.maximum[2]/step+.01))
				at := func(x, z int) render.V3 {
					return render.V3{float32(x) * step, c.heights[z*c.side+x], float32(z) * step}
				}
				for z := z0; z < z1; z++ {
					for x := x0; x < x1; x++ {
						a, b, g, h := at(x, z), at(x+1, z), at(x, z+1), at(x+1, z+1)
						m.Occluder(a, b, g)
						m.Occluder(b, h, g)
					}
				}
			}
		}
	})
	o.Parallel(len(w.stream.drawEntries), 64, func(m *render.TerrainOcclusion, lo, hi int) {
		for i := lo; i < hi; i++ {
			e := &w.stream.drawEntries[i]
			if e.vani != nil || e.object.rotor != nil || e.object.detailClass != 0 || e.batch == nil || e.batch.model == nil || e.radius < 2 || len(e.batch.model.occluders) == 0 {
				continue
			}
			d := e.center.Sub(eye)
			r := objectOccluderRange + e.radius
			if d.Dot(d) > r*r || !f.SphereVisible(e.center, e.radius) {
				continue
			}
			for _, t := range e.batch.model.occluders {
				m.Occluder(transformPoint(t[0], e.object.world), transformPoint(t[1], e.object.world), transformPoint(t[2], e.object.world))
			}
		}
	})
}

func (w *World) prepareCoarseTerrain() {
	w.coarse = nil
	for _, b := range []int{4, 8} {
		w.coarse = append(w.coarse, w.buildCoarseTerrain(b))
	}
}
