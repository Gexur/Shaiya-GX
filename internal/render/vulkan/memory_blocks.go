package vulkan

import (
	"fmt"
	"slices"
	"unsafe"

	vk "github.com/bbredesen/go-vk"
)

// Resources share large device allocations: drivers limit how many may be live
// at once (often 4096 on Windows) and round each one up to whole pages.
const (
	memoryBlockSize = 16 << 20
	// Larger resources get an allocation of their own.
	memoryDedicatedAbove = memoryBlockSize / 2
	memoryMinAlignment   = 256
)

// Buffers and optimally tiled images use separate blocks, so neighbors never
// need the buffer-image granularity.
type memoryPoolKey struct {
	kind  uint32
	image bool
}

type memoryBlock struct {
	key       memoryPoolKey
	memory    vk.DeviceMemory
	size      uint64
	free      spans
	live      int
	mapped    []byte // host-visible blocks stay mapped for their lifetime
	dedicated bool
}

// memoryRef is the range of a block bound to one resource.
type memoryRef struct {
	block        *memoryBlock
	offset, size uint64
}

func (r memoryRef) valid() bool { return r.block != nil }

// bytes is the mapping of a host-visible range.
func (r memoryRef) bytes() ([]byte, error) {
	if r.block == nil || r.block.mapped == nil {
		return nil, fmt.Errorf("Vulkan memory is not host visible")
	}
	return r.block.mapped[r.offset : r.offset+r.size : r.offset+r.size], nil
}

func (d *Device) allocate(requirements vk.MemoryRequirements, flags vk.MemoryPropertyFlags, image bool) (memoryRef, error) {
	props := &d.memory
	for i, kind := range props.MemoryTypes[:props.MemoryTypeCount] {
		if requirements.MemoryTypeBits&(1<<i) != 0 && kind.PropertyFlags&flags == flags {
			return d.allocateFrom(memoryPoolKey{uint32(i), image}, uint64(requirements.Size), max(uint64(requirements.Alignment), memoryMinAlignment))
		}
	}
	return memoryRef{}, fmt.Errorf("no Vulkan memory type with flags %#x", flags)
}

func (d *Device) allocateFrom(key memoryPoolKey, size, alignment uint64) (memoryRef, error) {
	if size <= memoryDedicatedAbove {
		for _, block := range d.blocks[key] {
			if offset, ok := block.free.take(size, alignment); ok {
				return d.use(block, offset, size), nil
			}
		}
		// A heap too full for a whole block may still hold the resource.
		if block, err := d.newBlock(key, memoryBlockSize, false); err == nil {
			offset, _ := block.free.take(size, alignment)
			return d.use(block, offset, size), nil
		}
	}
	block, err := d.newBlock(key, size, true)
	if err != nil {
		return memoryRef{}, err
	}
	offset, _ := block.free.take(size, 1)
	return d.use(block, offset, size), nil
}

func (d *Device) use(block *memoryBlock, offset, size uint64) memoryRef {
	block.live++
	if d.deviceLocal(block.key.kind) {
		d.gpuBytes += size
	}
	return memoryRef{block, offset, size}
}

func (d *Device) deviceLocal(kind uint32) bool {
	return d.memory.MemoryTypes[kind].PropertyFlags&vk.MEMORY_PROPERTY_DEVICE_LOCAL_BIT != 0
}

func (d *Device) newBlock(key memoryPoolKey, size uint64, dedicated bool) (*memoryBlock, error) {
	memory, err := vk.AllocateMemory(d.logical, &vk.MemoryAllocateInfo{
		AllocationSize: vk.DeviceSize(size), MemoryTypeIndex: key.kind,
	}, nil)
	if err != nil {
		return nil, err
	}
	block := &memoryBlock{key: key, memory: memory, size: size, free: spans{{0, size}}, dedicated: dedicated}
	if d.memory.MemoryTypes[key.kind].PropertyFlags&vk.MEMORY_PROPERTY_HOST_VISIBLE_BIT != 0 && !key.image {
		mapped, err := vk.MapMemory(d.logical, memory, 0, vk.DeviceSize(size), 0)
		if err != nil {
			vk.FreeMemory(d.logical, memory, nil)
			return nil, fmt.Errorf("map Vulkan memory block: %w", err)
		}
		block.mapped = unsafe.Slice((*byte)(unsafe.Pointer(mapped)), size)
	}
	if d.blocks == nil {
		d.blocks = make(map[memoryPoolKey][]*memoryBlock)
	}
	d.blocks[key] = append(d.blocks[key], block)
	return block, nil
}

// free releases a range. One empty block per pool is kept for reuse.
func (d *Device) free(r memoryRef) {
	block := r.block
	if block == nil {
		return
	}
	if d.deviceLocal(block.key.kind) {
		d.gpuBytes -= r.size
	}
	block.free.put(r.offset, r.size)
	block.live--
	if block.live != 0 {
		return
	}
	spare := slices.ContainsFunc(d.blocks[block.key], func(other *memoryBlock) bool {
		return other != block && other.live == 0
	})
	if block.dedicated || spare {
		d.blocks[block.key] = slices.DeleteFunc(d.blocks[block.key], func(other *memoryBlock) bool { return other == block })
		vk.FreeMemory(d.logical, block.memory, nil) // also unmaps
	}
}

func (d *Device) releaseBlocks() {
	for _, pool := range d.blocks {
		for _, block := range pool {
			vk.FreeMemory(d.logical, block.memory, nil)
		}
	}
	d.blocks = nil
}

// Allocations reports the live device allocations, their reserved bytes and
// the resources placed in them.
func (d *Device) Allocations() (allocations int, reserved uint64, resources int) {
	for _, pool := range d.blocks {
		for _, block := range pool {
			allocations++
			reserved += block.size
			resources += block.live
		}
	}
	return
}
