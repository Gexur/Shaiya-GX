package vulkan

import (
	"slices"
	"time"

	vk "github.com/bbredesen/go-vk"
)

const (
	mapVertexPage = 2 << 20
	mapIndexPage  = 512 << 10
	mapPackBytes  = 256 << 10
	mapPackTime   = time.Millisecond
)

// StreamedMapGeometry retains immutable field geometry across cell changes.
// A page never moves, and each deleted mesh's spans remain occupied until
// every frame that recorded them has reset.
type StreamedMapGeometry struct {
	// Crowd caches use larger pages to preserve long consecutive batches.
	Crowd                   bool
	pages                   []*mapGeometryPage
	meshes                  map[*Mesh]*streamedMapRange
	vertexBytes, indexBytes int
}

type mapGeometryPage struct {
	geometry          MapGeometry
	vertices, indices []mapSpan
	ranges            int
}

type streamedMapRange struct {
	page              *mapGeometryPage
	vertices, indices mapSpan
	references        int
	dead              bool
}

type mapSpan struct{ offset, size int }

func availableMapSpan(spans []mapSpan, size int) int {
	for i, span := range spans {
		if span.size >= size {
			return i
		}
	}
	return -1
}

func takeMapSpan(spans *[]mapSpan, i, size int) mapSpan {
	span := &(*spans)[i]
	result := mapSpan{span.offset, size}
	span.offset += size
	span.size -= size
	if span.size == 0 {
		*spans = slices.Delete(*spans, i, i+1)
	}
	return result
}

func returnMapSpan(spans []mapSpan, span mapSpan) []mapSpan {
	i, _ := slices.BinarySearchFunc(spans, span, func(a, b mapSpan) int { return a.offset - b.offset })
	if i > 0 && spans[i-1].offset+spans[i-1].size == span.offset {
		i--
		span.offset = spans[i].offset
		span.size += spans[i].size
		spans = slices.Delete(spans, i, i+1)
	}
	if i < len(spans) && span.offset+span.size == spans[i].offset {
		span.size += spans[i].size
		spans[i] = span
		return spans
	}
	return slices.Insert(spans, i, span)
}

func (r *streamedMapRange) recycle() {
	if r.dead && r.references == 0 {
		p := r.page
		p.vertices = returnMapSpan(p.vertices, r.vertices)
		p.indices = returnMapSpan(p.indices, r.indices)
		p.ranges--
	}
}

func (r *streamedMapRange) location() MapMeshRange {
	stride := meshStride
	if r.page.geometry.packed.skinned {
		stride = skinStride
	}
	return MapMeshRange{
		firstIndex:  uint32(r.indices.offset / 4),
		indexCount:  uint32(r.indices.size / 4),
		baseVertex:  int32(r.vertices.offset / stride),
		vertexCount: r.vertices.size / stride,
		streamed:    r,
	}
}

// IncludeStreamedMapMesh returns the stable page of a packed field mesh.
// Newly visible geometry beyond this frame's budget uses its original mesh.
func (f *Frame) IncludeStreamedMapMesh(g *StreamedMapGeometry, mesh *Mesh, vertexLimit, indexLimit int) (*MapGeometry, MapMeshRange, bool) {
	return f.includeStreamedMesh(g, mesh, vertexLimit, indexLimit, true)
}

// WarmStreamedMapMesh uses only the frame's remaining packing allowance.
// A false result asks the caller to retry on the next frame. Oversized meshes
// keep the serial path, just as they would during drawing.
func (f *Frame) WarmStreamedMapMesh(g *StreamedMapGeometry, mesh *Mesh, vertexLimit, indexLimit int) bool {
	if mesh == nil || mesh.closed || mesh.device != f.device || g.meshes[mesh] != nil {
		return true
	}
	bytes := mesh.vertexSize + int(mesh.indexCount)*4
	if bytes > mapPackBytes {
		return true
	}
	if bytes > mapPackBytes-f.mapPackBytes || f.mapPackTime >= mapPackTime {
		return false
	}
	f.IncludeStreamedMapMesh(g, mesh, vertexLimit, indexLimit)
	return true
}

func (f *Frame) IncludeStreamedCrowdMesh(g *StreamedMapGeometry, mesh *Mesh, vertexLimit, indexLimit int, limitPacking bool) (*MapGeometry, MapMeshRange, bool) {
	return f.includeStreamedMesh(g, mesh, vertexLimit, indexLimit, limitPacking)
}

func (f *Frame) includeStreamedMesh(g *StreamedMapGeometry, mesh *Mesh, vertexLimit, indexLimit int, limitPacking bool) (*MapGeometry, MapMeshRange, bool) {
	if f.err != nil || mesh == nil || mesh.closed || mesh.device != f.device {
		return nil, MapMeshRange{}, false
	}
	if r := g.meshes[mesh]; r != nil {
		return &r.page.geometry, r.location(), true
	}
	vertices, indices := mesh.vertexSize, int(mesh.indexCount)*4
	bytes := vertices + indices
	if limitPacking {
		if bytes > mapPackBytes-f.mapPackBytes || f.mapPackTime >= mapPackTime {
			return nil, MapMeshRange{}, false
		}
		begin := time.Now()
		f.mapPackBytes += bytes
		defer func() { f.mapPackTime += time.Since(begin) }()
	}
	r := g.include(mesh, vertices, indices, vertexLimit, indexLimit)
	if r == nil {
		return nil, MapMeshRange{}, false
	}
	return &r.page.geometry, r.location(), true
}

func (g *StreamedMapGeometry) include(mesh *Mesh, vertices, indices, vertexLimit, indexLimit int) *streamedMapRange {
	for _, page := range g.pages {
		if r, fits := page.include(mesh, vertices, indices); fits {
			if r != nil {
				g.meshes[mesh] = r
			}
			return r
		}
	}
	vertexPage, indexPage := mapVertexPage, mapIndexPage
	if g.Crowd {
		vertexPage, indexPage = 8<<20, 2<<20
	}
	vertexBytes := min(vertexPage, vertexLimit-g.vertexBytes)
	indexBytes := min(indexPage, indexLimit-g.indexBytes)
	if vertexBytes < vertices || indexBytes < indices {
		return nil
	}
	d := mesh.device
	packed := &Mesh{device: d, skinned: mesh.skinned, indexType: vk.INDEX_TYPE_UINT32}
	var err error
	packed.vertex, err = d.newGeometryBuffer(vk.DeviceSize(vertexBytes), vk.BUFFER_USAGE_VERTEX_BUFFER_BIT)
	if err == nil {
		packed.index, err = d.newGeometryBuffer(vk.DeviceSize(indexBytes), vk.BUFFER_USAGE_INDEX_BUFFER_BIT)
	}
	if err != nil {
		packed.Close()
		return nil
	}
	page := &mapGeometryPage{
		geometry: MapGeometry{packed: packed},
		vertices: []mapSpan{{0, vertexBytes}},
		indices:  []mapSpan{{0, indexBytes}},
	}
	r, _ := page.include(mesh, vertices, indices)
	if r == nil {
		packed.Close()
		return nil
	}
	g.pages = append(g.pages, page)
	g.vertexBytes += vertexBytes
	g.indexBytes += indexBytes
	if g.meshes == nil {
		g.meshes = make(map[*Mesh]*streamedMapRange)
	}
	g.meshes[mesh] = r
	return r
}

// A failed copy must leave both free spans available without trying more pages.
func (p *mapGeometryPage) include(mesh *Mesh, vertices, indices int) (r *streamedMapRange, fits bool) {
	if p.geometry.packed.skinned != mesh.skinned || p.geometry.packed.device != mesh.device {
		return nil, false
	}
	v := availableMapSpan(p.vertices, vertices)
	i := availableMapSpan(p.indices, indices)
	if v < 0 || i < 0 {
		return nil, false
	}
	if !p.geometry.copyMesh(mesh, p.vertices[v].offset, p.indices[i].offset) {
		return nil, true
	}
	r = &streamedMapRange{
		page:     p,
		vertices: takeMapSpan(&p.vertices, v, vertices),
		indices:  takeMapSpan(&p.indices, i, indices),
	}
	packed := p.geometry.packed
	packed.indexCount = max(packed.indexCount, uint32((r.indices.offset+indices)/4))
	p.ranges++
	return r, true
}

func (g *StreamedMapGeometry) Trim() {
	for mesh, r := range g.meshes {
		if mesh.closed {
			delete(g.meshes, mesh)
			r.dead = true
			r.recycle()
		}
	}
	// Keep one empty page available for new cells. Release excess pages one
	// at a time so a residency change cannot destroy many allocations at once.
	empty := false
	for i, p := range g.pages {
		if p.ranges != 0 {
			continue
		}
		if !empty {
			empty = true
			continue
		}
		g.vertexBytes -= int(p.geometry.packed.vertex.size)
		g.indexBytes -= int(p.geometry.packed.index.size)
		p.geometry.Close()
		g.pages = slices.Delete(g.pages, i, i+1)
		return
	}
}

func (g *StreamedMapGeometry) Close() {
	for _, p := range g.pages {
		p.geometry.Close()
	}
	*g = StreamedMapGeometry{Crowd: g.Crowd}
}
