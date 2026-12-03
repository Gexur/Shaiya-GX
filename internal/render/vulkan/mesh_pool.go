package vulkan

import (
	"math/bits"

	vk "github.com/bbredesen/go-vk"
)

// MeshBufferPool reuses idle vertex and index allocations within one streamed
// field. Meshes return buffers after their last queued draw retires.
type MeshBufferPool struct {
	device       *Device
	buffers      map[vk.DeviceSize][]allocation
	bytes, count int
}

func (d *Device) NewMeshBufferPool() *MeshBufferPool {
	return &MeshBufferPool{device: d, buffers: make(map[vk.DeviceSize][]allocation)}
}

func (p *MeshBufferPool) NewMesh(vertices []byte, indices []uint32) (*Mesh, error) {
	if p.buffers == nil {
		return p.device.NewMesh(vertices, indices)
	}
	return p.device.newMesh(vertices, indices, meshStride, false, p)
}

const (
	meshPoolBytes   = 32 << 20
	meshPoolBuffers = 1024
	meshIdleBytes   = 12 << 20
	meshIdleBuffers = 384
)

func (p *MeshBufferPool) take(size int) (allocation, error) {
	// Small allocations use page-sized classes. For larger ones, round
	// more gradually than powers of two to limit live mesh storage.
	step := max(4096, 1<<max(0, bits.Len(uint(size-1))-3))
	capacity := vk.DeviceSize((size + step - 1) &^ (step - 1))
	if idle := p.buffers[capacity]; len(idle) != 0 && (p.device.deviceGeometry || !idle[len(idle)-1].staged) {
		last := len(idle) - 1
		buffer := idle[last]
		idle[last] = allocation{}
		if last == 0 {
			delete(p.buffers, capacity)
		} else {
			p.buffers[capacity] = idle[:last]
		}
		p.count--
		p.bytes -= int(capacity)
		return buffer, nil
	}
	return p.device.newGeometryBuffer(capacity, vk.BUFFER_USAGE_VERTEX_BUFFER_BIT|vk.BUFFER_USAGE_INDEX_BUFFER_BIT)
}

func (p *MeshBufferPool) put(buffer *allocation) {
	if buffer.buffer == 0 {
		return
	}
	if p.buffers == nil || p.count >= meshPoolBuffers || int(buffer.size) > meshPoolBytes-p.bytes {
		buffer.close(p.device)
		return
	}
	p.buffers[buffer.size] = append(p.buffers[buffer.size], *buffer)
	p.bytes += int(buffer.size)
	p.count++
	*buffer = allocation{}
}

// Trim returns excess idle buffers gradually during normal field updates.
func (p *MeshBufferPool) Trim() {
	if p == nil || p.bytes <= meshIdleBytes && p.count <= meshIdleBuffers {
		return
	}
	// Prefer keeping small allocations that can quickly be reused by props.
	var largest vk.DeviceSize
	for size := range p.buffers {
		largest = max(largest, size)
	}
	idle := p.buffers[largest]
	last := len(idle) - 1
	idle[last].close(p.device)
	if last == 0 {
		delete(p.buffers, largest)
	} else {
		p.buffers[largest] = idle[:last]
	}
	p.bytes -= int(largest)
	p.count--
}

// Close frees idle buffers and prevents retired draws from refilling the pool.
func (p *MeshBufferPool) Close() {
	if p == nil {
		return
	}
	for _, idle := range p.buffers {
		for i := range idle {
			idle[i].close(p.device)
		}
	}
	p.buffers, p.bytes, p.count = nil, 0, 0
}
