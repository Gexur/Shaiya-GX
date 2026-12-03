package vulkan

import (
	vk "github.com/bbredesen/go-vk"
)

// Geometry that rarely changes lives in device memory on discrete adapters.
// The CPU writes it into staging chunks and the next submission copies it
// before any draw.

const geometryChunk = 4 << 20

type bufferCopy struct {
	source, target vk.Buffer
	region         vk.BufferCopy
}

type geometryBatch struct {
	chunks []allocation
	used   int // bytes of the last chunk
	copies []bufferCopy
}

// newGeometryBuffer prefers device memory and falls back to host memory.
func (d *Device) newGeometryBuffer(size vk.DeviceSize, usage vk.BufferUsageFlags) (allocation, error) {
	if d.deviceGeometry {
		a, err := d.newBuffer(size, usage|vk.BUFFER_USAGE_TRANSFER_DST_BIT, vk.MEMORY_PROPERTY_DEVICE_LOCAL_BIT)
		if err == nil {
			a.staged = true
			return a, nil
		}
	}
	return d.newBuffer(size, usage, vk.MEMORY_PROPERTY_HOST_VISIBLE_BIT|vk.MEMORY_PROPERTY_HOST_COHERENT_BIT)
}

// writeBuffer stores data at offset, directly or through staging.
func (d *Device) writeBuffer(target allocation, offset int, data []byte) error {
	if !target.staged {
		mapped, err := target.memory.bytes()
		if err != nil {
			return err
		}
		copy(mapped[offset:], data)
		return nil
	}
	b := &d.geometry
	last := len(b.chunks) - 1
	if last < 0 || b.used+len(data) > int(b.chunks[last].size) {
		chunk, err := d.stagingChunk(len(data))
		if err != nil {
			return err
		}
		b.chunks, b.used = append(b.chunks, chunk), 0
		last++
	}
	mapped, err := b.chunks[last].memory.bytes()
	if err != nil {
		return err
	}
	copy(mapped[b.used:], data)
	b.copies = append(b.copies, bufferCopy{b.chunks[last].buffer, target.buffer,
		vk.BufferCopy{SrcOffset: vk.DeviceSize(b.used), DstOffset: vk.DeviceSize(offset), Size: vk.DeviceSize(len(data))}})
	b.used = (b.used + len(data) + 15) &^ 15
	return nil
}

func (d *Device) stagingChunk(size int) (allocation, error) {
	if size <= geometryChunk {
		if n := len(d.freeChunks); n != 0 {
			chunk := d.freeChunks[n-1]
			d.freeChunks = d.freeChunks[:n-1]
			return chunk, nil
		}
		size = geometryChunk
	}
	return d.newBuffer(vk.DeviceSize((size+15)&^15), vk.BUFFER_USAGE_TRANSFER_SRC_BIT,
		vk.MEMORY_PROPERTY_HOST_VISIBLE_BIT|vk.MEMORY_PROPERTY_HOST_COHERENT_BIT)
}

func (b *geometryBatch) record(cmd vk.CommandBuffer) {
	if len(b.copies) == 0 {
		return
	}
	barrier := func(from, to vk.PipelineStageFlags2, read, write vk.AccessFlags2) {
		vk.CmdPipelineBarrier2(cmd, &vk.DependencyInfo{PMemoryBarriers: []vk.MemoryBarrier2{{
			SrcStageMask: from, SrcAccessMask: read, DstStageMask: to, DstAccessMask: write,
		}}})
	}
	// Reused ranges may still be read by the previous submission.
	barrier(vk.PIPELINE_STAGE_2_ALL_COMMANDS_BIT, vk.PIPELINE_STAGE_2_COPY_BIT, 0, vk.ACCESS_2_TRANSFER_WRITE_BIT)
	written := make(map[vk.Buffer][]span)
	for _, c := range b.copies {
		next := span{uint64(c.region.DstOffset), uint64(c.region.Size)}
		for _, old := range written[c.target] {
			if next.offset < old.offset+old.size && old.offset < next.offset+next.size {
				barrier(vk.PIPELINE_STAGE_2_COPY_BIT, vk.PIPELINE_STAGE_2_COPY_BIT, vk.ACCESS_2_TRANSFER_WRITE_BIT, vk.ACCESS_2_TRANSFER_WRITE_BIT)
				clear(written)
				break
			}
		}
		written[c.target] = append(written[c.target], next)
		vk.CmdCopyBuffer(cmd, c.source, c.target, []vk.BufferCopy{c.region})
	}
	barrier(vk.PIPELINE_STAGE_2_COPY_BIT, vk.PIPELINE_STAGE_2_ALL_COMMANDS_BIT, vk.ACCESS_2_TRANSFER_WRITE_BIT, vk.ACCESS_2_MEMORY_READ_BIT)
}

// drop forgets copies into a buffer that is destroyed before submission.
func (b *geometryBatch) drop(target vk.Buffer) {
	kept := b.copies[:0]
	for _, c := range b.copies {
		if c.target != target {
			kept = append(kept, c)
		}
	}
	b.copies = kept
}

func (b *geometryBatch) complete(d *Device) {
	for i := range b.chunks {
		if int(b.chunks[i].size) == geometryChunk && len(d.freeChunks) < 2 {
			d.freeChunks = append(d.freeChunks, b.chunks[i])
		} else {
			b.chunks[i].close(d)
		}
	}
	*b = geometryBatch{}
}
