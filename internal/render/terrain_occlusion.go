package render

import (
	"math"
	"runtime"
	"sync"
	"sync/atomic"
)

// TerrainOcclusion is a conservative CPU depth mask for the CURRENT camera.
// Cells are sampled at their centres, so triangles sharing an edge leave no
// gap. Depth is the farthest reciprocal W across the cell; tests add a guard cell.
// The scene supplies terrain lower envelopes or actual opaque dungeon triangles.
// There is no previous-frame visibility, GPU readback or query wait.
type TerrainOcclusion struct {
	Width, Height        int
	view, projection, vp M4
	depth                []float32
	covered              bool
	workers              []*TerrainOcclusion
	Culled               int
}

func NewTerrainOcclusion(w, h int) *TerrainOcclusion {
	return &TerrainOcclusion{Width: w, Height: h, depth: make([]float32, w*h)}
}
func (o *TerrainOcclusion) Reset(view, projection M4) {
	o.view, o.projection, o.vp = view, projection, view.Mul(projection)
	clear(o.depth)
	o.covered = false
	o.Culled = 0
}

// Parallel lets workers fill private masks and keeps the nearest occluder.
func (o *TerrainOcclusion) Parallel(count, grain int, work func(o *TerrainOcclusion, lo, hi int)) {
	workers := max(1, min(runtime.GOMAXPROCS(0), count/grain, 4))
	for len(o.workers) < workers-1 {
		o.workers = append(o.workers, NewTerrainOcclusion(o.Width, o.Height))
	}
	var next atomic.Int64
	run := func(m *TerrainOcclusion) {
		for {
			hi := int(next.Add(int64(grain)))
			lo := hi - grain
			if lo >= count {
				return
			}
			work(m, lo, min(hi, count))
		}
	}
	var group sync.WaitGroup
	for _, m := range o.workers[:workers-1] {
		m.Reset(o.view, o.projection)
		group.Go(func() { run(m) })
	}
	run(o)
	group.Wait()
	for _, m := range o.workers[:workers-1] {
		if m.covered {
			o.covered = true
			for i, z := range m.depth {
				if z > o.depth[i] {
					o.depth[i] = z
				}
			}
		}
	}
}

type occlusionPoint struct{ x, y, z float32 }

func (o *TerrainOcclusion) project(p V3) (occlusionPoint, bool) {
	m := o.vp
	w := p[0]*m[3] + p[1]*m[7] + p[2]*m[11] + m[15]
	if w <= .1 || math.IsNaN(float64(w)) || math.IsInf(float64(w), 0) {
		return occlusionPoint{}, false
	}
	x := (p[0]*m[0] + p[1]*m[4] + p[2]*m[8] + m[12]) / w
	y := (p[0]*m[1] + p[1]*m[5] + p[2]*m[9] + m[13]) / w
	if math.IsNaN(float64(x)) || math.IsNaN(float64(y)) || math.IsInf(float64(x), 0) || math.IsInf(float64(y), 0) {
		return occlusionPoint{}, false
	}
	return occlusionPoint{(x + 1) * .5 * float32(o.Width), (1 - y) * .5 * float32(o.Height), 1 / w}, true
}
func cross2(a, b, c occlusionPoint) float32 { return (b.x-a.x)*(c.y-a.y) - (b.y-a.y)*(c.x-a.x) }

const occlusionNear = .1

// Occluder samples cell centres, so triangles sharing an edge leave no gap.
// The guard cell in rectangleHidden absorbs the half-cell silhouette error.
func (o *TerrainOcclusion) Occluder(a, b, c V3) {
	m := &o.vp
	in := [3]V3{a, b, c}
	var h [3][3]float32
	behind := 0
	for i, p := range in {
		h[i] = [3]float32{
			p[0]*m[0] + p[1]*m[4] + p[2]*m[8] + m[12],
			p[0]*m[1] + p[1]*m[5] + p[2]*m[9] + m[13],
			p[0]*m[3] + p[1]*m[7] + p[2]*m[11] + m[15],
		}
		if h[i][2] < occlusionNear {
			behind++
		}
	}
	if behind == 3 ||
		h[0][0] > h[0][2] && h[1][0] > h[1][2] && h[2][0] > h[2][2] ||
		h[0][0] < -h[0][2] && h[1][0] < -h[1][2] && h[2][0] < -h[2][2] ||
		h[0][1] > h[0][2] && h[1][1] > h[1][2] && h[2][1] > h[2][2] ||
		h[0][1] < -h[0][2] && h[1][1] < -h[1][2] && h[2][1] < -h[2][2] {
		return
	}
	var q [4]occlusionPoint
	n := 0
	put := func(v [3]float32) {
		w := 1 / v[2]
		q[n] = occlusionPoint{(v[0]*w + 1) * .5 * float32(o.Width), (1 - v[1]*w) * .5 * float32(o.Height), w}
		n++
	}
	for i := range 3 {
		u, v := h[i], h[(i+1)%3]
		if u[2] >= occlusionNear {
			put(u)
		}
		if behind > 0 && (u[2] >= occlusionNear) != (v[2] >= occlusionNear) {
			// Same endpoint order on both triangles of an edge.
			if u[2] > v[2] {
				u, v = v, u
			}
			t := (occlusionNear - u[2]) / (v[2] - u[2])
			put([3]float32{u[0] + (v[0]-u[0])*t, u[1] + (v[1]-u[1])*t, occlusionNear})
		}
	}
	for i := 2; i < n; i++ {
		o.fill(q[0], q[i-1], q[i])
	}
}

func (o *TerrainOcclusion) fill(a, b, c occlusionPoint) {
	area := cross2(a, b, c)
	if area < 0 {
		b, c = c, b
		area = -area
	}
	if !(area > .01) {
		return
	}
	minY, maxY := min(a.y, b.y, c.y), max(a.y, b.y, c.y)
	y0, y1 := max(0, int(math.Ceil(float64(max(minY, -1)-.5)))), min(o.Height-1, int(math.Floor(float64(min(maxY, float32(o.Height)+1)-.5))))
	if y0 > y1 {
		return
	}
	dzdx := ((b.z-a.z)*(c.y-a.y) - (c.z-a.z)*(b.y-a.y)) / area
	dzdy := ((b.x-a.x)*(c.z-a.z) - (c.x-a.x)*(b.z-a.z)) / area
	base := a.z - dzdx*a.x - dzdy*a.y + min(dzdx, 0) + min(dzdy, 0)
	v := [3]occlusionPoint{a, b, c}
	for y := y0; y <= y1; y++ {
		cy := float32(y) + .5
		l, r := float32(math.MaxFloat32), float32(-math.MaxFloat32)
		for i := range 3 {
			p, n := v[i], v[(i+1)%3]
			if p.y > n.y {
				p, n = n, p
			}
			if cy < p.y || cy > n.y || p.y == n.y {
				continue
			}
			x := p.x + (n.x-p.x)*((cy-p.y)/(n.y-p.y))
			l, r = min(l, x), max(r, x)
		}
		l, r = max(l, 0), min(r, float32(o.Width))
		if l > r {
			continue
		}
		x0, x1 := int(math.Ceil(float64(l-.5))), min(o.Width-1, int(math.Floor(float64(r-.5))))
		row := o.depth[y*o.Width : (y+1)*o.Width]
		z := base + dzdy*float32(y) + dzdx*float32(x0)
		for x := x0; x <= x1; x++ {
			if z > row[x] {
				row[x] = z
				o.covered = true
			}
			z += dzdx
		}
	}
}

func (o *TerrainOcclusion) Box(lo, hi V3) bool {
	if o.BoxHidden(lo, hi) {
		o.Culled++
		return true
	}
	return false
}

// BoxHidden does not update statistics. Workers may read the finished mask
// while the render thread waits for their results.
func (o *TerrainOcclusion) BoxHidden(lo, hi V3) bool {
	if o == nil || !o.covered {
		return false
	}
	minX, minY := float32(math.MaxFloat32), float32(math.MaxFloat32)
	maxX, maxY, near := float32(-math.MaxFloat32), float32(-math.MaxFloat32), float32(0)
	for i := 0; i < 8; i++ {
		p := lo
		for axis := 0; axis < 3; axis++ {
			if i&(1<<axis) != 0 {
				p[axis] = hi[axis]
			}
		}
		q, ok := o.project(p)
		if !ok {
			return false
		}
		minX = min(minX, q.x)
		maxX = max(maxX, q.x)
		minY = min(minY, q.y)
		maxY = max(maxY, q.y)
		near = max(near, q.z)
	}
	return o.rectangleHidden(minX, minY, maxX, maxY, near)
}
func (o *TerrainOcclusion) rectangle(minX, minY, maxX, maxY, near float32) bool {
	if o.rectangleHidden(minX, minY, maxX, maxY, near) {
		o.Culled++
		return true
	}
	return false
}

func (o *TerrainOcclusion) rectangleHidden(minX, minY, maxX, maxY, near float32) bool {
	// A one-cell guard includes projection/animation and rasterization margins.
	x0, y0 := int(math.Floor(float64(minX)))-1, int(math.Floor(float64(minY)))-1
	x1, y1 := int(math.Ceil(float64(maxX)))+1, int(math.Ceil(float64(maxY)))+1
	if x0 < 0 || y0 < 0 || x1 >= o.Width || y1 >= o.Height {
		return false
	}
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if o.depth[y*o.Width+x] <= near*1.0001+.000001 {
				return false
			}
		}
	}
	return true
}

// ActiveOcclusion returns the mask only for the camera which built it.
func (s *Scene3D) ActiveOcclusion() *TerrainOcclusion {
	o := s.Occlusion
	if o == nil || !o.covered || s.Shadow || s.ClipPlane != [4]float32{} || s.View != o.view || s.VisibilityProjection() != o.projection {
		return nil
	}
	return o
}

func (s *Scene3D) OccludedBox(lo, hi V3) bool {
	return s.ActiveOcclusion().Box(lo, hi)
}

// PointMayBeHidden supplies an early visibility witness for a containing box.
// If this cell cannot hide a point inside the box, the box test cannot pass.
func (o *TerrainOcclusion) PointMayBeHidden(point V3) bool {
	p, ok := o.project(point)
	if !ok {
		return true
	}
	if p.x < 0 || p.y < 0 || p.x >= float32(o.Width) || p.y >= float32(o.Height) {
		return false
	}
	// Leave slack in reciprocal depth for projection rounding.
	return o.depth[int(p.y)*o.Width+int(p.x)] > p.z*.9999
}

// PointHidden reports a point behind the mask's static geometry. Characters are
// never in the mask, so an overlay is hidden by the map and not by a fighter.
func (s *Scene3D) PointHidden(point V3) bool {
	o := s.ActiveOcclusion()
	if o == nil {
		return false
	}
	p, ok := o.project(point)
	if !ok || p.x < 0 || p.y < 0 || p.x >= float32(o.Width) || p.y >= float32(o.Height) {
		return false
	}
	return o.depth[int(p.y)*o.Width+int(p.x)] > p.z*1.0001+.000001
}
func (s *Scene3D) OccludedSphere(c V3, r float32) bool {
	if math.IsNaN(float64(r)) || math.IsInf(float64(r), 0) || r < 0 {
		return false
	}
	d := V3{r, r, r}
	return s.OccludedBox(c.Sub(d), c.Add(d))
}

// SphereHidden reads the current camera mask without touching render statistics.
func (o *TerrainOcclusion) SphereHidden(c V3, radius float32) bool {
	if o == nil || math.IsNaN(float64(radius)) || math.IsInf(float64(radius), 0) || radius < 0 {
		return false
	}
	d := V3{radius, radius, radius}
	return o.BoxHidden(c.Sub(d), c.Add(d))
}
func (s *Scene3D) meshOccluded(m *Mesh, world M4) bool {
	if s.Occlusion == nil || m == nil || !m.boundsValid {
		return false
	}
	return s.ModelBoundsOccluded(m.minimum, m.maximum, world)
}

// ModelBoundsOccluded tests local-space bounds using the regular mesh path.
func (s *Scene3D) ModelBoundsOccluded(minimum, maximum V3, world M4) bool {
	o := s.ActiveOcclusion()
	if o == nil {
		return false
	}
	lo, hi := V3{math.MaxFloat32, math.MaxFloat32, math.MaxFloat32}, V3{-math.MaxFloat32, -math.MaxFloat32, -math.MaxFloat32}
	for i := 0; i < 8; i++ {
		p := minimum
		for axis := 0; axis < 3; axis++ {
			if i&(1<<axis) != 0 {
				p[axis] = maximum[axis]
			}
		}
		for axis := 0; axis < 3; axis++ {
			v := p[0]*world[axis] + p[1]*world[4+axis] + p[2]*world[8+axis] + world[12+axis]
			lo[axis] = min(lo[axis], v)
			hi[axis] = max(hi[axis], v)
		}
	}
	return o.Box(lo, hi)
}
func (s *Scene3D) visibleEffectInstances(m *Mesh, worlds []M4, colors [][4]float32) ([]M4, [][4]float32) {
	if s.Occlusion == nil {
		return worlds, colors
	}
	first := -1
	for i, w := range worlds {
		if s.meshOccluded(m, w) {
			first = i
			break
		}
	}
	if first < 0 {
		return worlds, colors
	}
	s.occlusionWorlds = append(s.occlusionWorlds[:0], worlds[:first]...)
	s.occlusionColors = append(s.occlusionColors[:0], colors[:first]...)
	for i := first + 1; i < len(worlds); i++ {
		if !s.meshOccluded(m, worlds[i]) {
			s.occlusionWorlds = append(s.occlusionWorlds, worlds[i])
			s.occlusionColors = append(s.occlusionColors, colors[i])
		}
	}
	return s.occlusionWorlds, s.occlusionColors
}

// OccludedLabel tests the entire screen-space label, including outline padding.
// Its depth is constant just as in the name sprite shader.
func (s *Scene3D) OccludedLabel(anchor V3, x, y, width, height, viewportW, viewportH int) bool {
	o := s.Occlusion
	if o == nil || !o.covered || viewportW <= 0 || viewportH <= 0 || s.Shadow || s.ClipPlane != [4]float32{} || s.View != o.view || s.VisibilityProjection() != o.projection {
		return false
	}
	p, ok := o.project(anchor)
	if !ok {
		return false
	}
	sx, sy := float32(o.Width)/float32(viewportW), float32(o.Height)/float32(viewportH)
	// Include the Unicode raster texture's generous overhang area, not just
	// advances: combining marks and italic/script glyphs can extend beyond it.
	pad := height*3 + 3
	return o.rectangle(float32(x-pad)*sx, float32(y-pad)*sy, float32(x+width+pad)*sx, float32(y+height+pad)*sy, p.z)
}

// Matches permits reuse only for an identical current camera, never stale visibility.
func (o *TerrainOcclusion) Matches(view, projection M4) bool {
	return o != nil && o.view == view && o.projection == projection
}
