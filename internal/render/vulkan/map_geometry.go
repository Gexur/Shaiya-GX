package vulkan

import (
	"unsafe"

	vk "github.com/bbredesen/go-vk"
)

// MapGeometry packs immutable meshes for one map without changing their
// vertex or index order. Draw references keep the shared buffers alive.
type MapGeometry struct {
	packed                        *Mesh
	meshes                        map[*Mesh]MapMeshRange
	vertexCapacity, indexCapacity int
	effectKeyCapacity             int
}

type MapMeshRange struct {
	firstIndex, indexCount        uint32
	baseVertex                    int32
	vertexCount                   int
	effectKeyBase, effectKeyCount int
	streamed                      *streamedMapRange
}

func (g *MapGeometry) Include(mesh *Mesh, vertexLimit, indexLimit int) (MapMeshRange, bool) {
	if mesh == nil || mesh.closed {
		return MapMeshRange{}, false
	}
	if r, present := g.meshes[mesh]; present {
		return r, true
	}
	d := mesh.device
	if g.packed == nil {
		g.packed = &Mesh{device: d, skinned: mesh.skinned, indexType: vk.INDEX_TYPE_UINT32}
		g.meshes = make(map[*Mesh]MapMeshRange)
	}
	packed := g.packed
	vertexBytes := packed.vertexSize + mesh.vertexSize
	indexBytes := (int(packed.indexCount) + int(mesh.indexCount)) * 4
	if packed.device != d || packed.skinned != mesh.skinned || vertexBytes > vertexLimit || indexBytes > indexLimit {
		return MapMeshRange{}, false
	}
	if !g.reserve(&packed.vertex, &g.vertexCapacity, packed.vertexSize, vertexBytes, vertexLimit, vk.BUFFER_USAGE_VERTEX_BUFFER_BIT) ||
		!g.reserve(&packed.index, &g.indexCapacity, int(packed.indexCount)*4, indexBytes, indexLimit, vk.BUFFER_USAGE_INDEX_BUFFER_BIT) {
		return MapMeshRange{}, false
	}
	// Map whole buffers so writes at arbitrary suballocation offsets do not
	// depend on the adapter's minimum memory mapping alignment.
	if !g.copyMesh(mesh, packed.vertexSize, int(packed.indexCount)*4) {
		return MapMeshRange{}, false
	}
	stride := meshStride
	if packed.skinned {
		stride = skinStride
	}
	r := MapMeshRange{
		firstIndex: packed.indexCount, indexCount: mesh.indexCount,
		baseVertex: int32(packed.vertexSize / stride), vertexCount: mesh.vertexSize / stride,
	}
	g.meshes[mesh] = r
	packed.vertexSize, packed.indexCount = vertexBytes, uint32(indexBytes/4)
	return r, true
}

func (g *MapGeometry) reserve(dst *allocation, capacity *int, used, size, limit int, usage vk.BufferUsageFlags) bool {
	if size <= *capacity {
		return true
	}
	d := g.packed.device
	next := min(limit, max(1<<16, size, *capacity*2))
	buffer, err := d.newBuffer(vk.DeviceSize(next), usage, vk.MEMORY_PROPERTY_HOST_VISIBLE_BIT|vk.MEMORY_PROPERTY_HOST_COHERENT_BIT)
	if err != nil {
		return false
	}
	if used > 0 {
		ok := d.copyMapped(*dst, buffer, used, 0)
		if !ok {
			buffer.close(d)
			return false
		}
	}
	// Queued draws use the replacement at the same offsets. Submitted
	// commands keep the old allocation until their presentation fence retires.
	d.retireBuffer(*dst)
	*dst, *capacity = buffer, next
	return true
}

func (g *MapGeometry) copyMesh(mesh *Mesh, vertexOffset, indexOffset int) bool {
	d := g.packed.device
	narrow := mesh.indexType == vk.INDEX_TYPE_UINT16
	indexBytes := int(mesh.indexCount) * 4
	if narrow {
		indexBytes /= 2
	}
	return d.copyGeometry(mesh.vertexData, mesh.vertex, g.packed.vertex, mesh.vertexSize, vertexOffset, mesh.vertexSize, false) &&
		d.copyGeometry(mesh.indexData, mesh.index, g.packed.index, indexBytes, indexOffset, int(mesh.indexCount)*4, narrow)
}

// copyGeometry writes a mesh buffer into a packed one, reading the CPU copy of
// device-local sources.
func (d *Device) copyGeometry(data []byte, source, target allocation, size, offset, outputBytes int, expandIndices bool) bool {
	if data == nil {
		var err error
		if data, err = source.memory.bytes(); err != nil {
			return false
		}
	}
	data = data[:size]
	if expandIndices {
		wide := make([]uint32, outputBytes/4)
		for i, index := range unsafe.Slice((*uint16)(unsafe.Pointer(&data[0])), size/2) {
			wide[i] = uint32(index)
		}
		data = unsafe.Slice((*byte)(unsafe.Pointer(&wide[0])), outputBytes)
	}
	return d.writeBuffer(target, offset, data) == nil
}

// copyMapped copies between host-visible buffers.
func (d *Device) copyMapped(source, target allocation, size, offset int) bool {
	input, err := source.memory.bytes()
	if err != nil {
		return false
	}
	output, err := target.memory.bytes()
	if err != nil {
		return false
	}
	copy(output[offset:], input[:size])
	return true
}

func (g *MapGeometry) Trim() {
	dead := 0
	for mesh := range g.meshes {
		if mesh.closed {
			dead++
		}
	}
	if dead > 0 && dead*4 >= len(g.meshes) {
		g.Close()
	}
}

func (g *MapGeometry) Close() {
	g.packed.Close()
	*g = MapGeometry{}
}
