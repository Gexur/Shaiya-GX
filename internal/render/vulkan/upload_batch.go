package vulkan

import (
	"fmt"

	vk "github.com/bbredesen/go-vk"
)

const textureUploadBudget = 8 << 20

type uploadedImage struct {
	image            attachment
	pending, retired bool
}

type textureCopy struct {
	target       *uploadedImage
	subresources vk.ImageSubresourceRange
	regions      []vk.BufferImageCopy
}

type textureUploadBatch struct {
	staging allocation
	mapped  []byte
	used    int
	copies  []textureCopy
}

func (d *Device) EnableTextureBatches() { d.batchTextures = true }

func (d *Device) stageTexture(image attachment, subresources vk.ImageSubresourceRange, size int, levels [][]byte, regions []vk.BufferImageCopy) (attachment, error) {
	batch := &d.uploads
	const alignment = 16 // accommodates all supported compressed block sizes
	start := (batch.used + alignment - 1) &^ (alignment - 1)
	if len(batch.copies) > 0 && (start+size > textureUploadBudget || len(batch.copies) == 128) {
		if err := d.submitAndWait(vk.SubmitInfo2{}, nil); err != nil {
			return attachment{}, err
		}
		start = 0
	}
	if batch.staging.buffer == 0 {
		for i := len(d.freeUploads) - 1; i >= 0; i-- {
			if len(d.freeUploads[i].mapped) >= size {
				*batch = d.freeUploads[i]
				d.freeUploads[i] = d.freeUploads[len(d.freeUploads)-1]
				d.freeUploads = d.freeUploads[:len(d.freeUploads)-1]
				break
			}
		}
		if batch.staging.buffer == 0 {
			capacity := max(size, textureUploadBudget)
			var err error
			batch.staging, err = d.newBuffer(vk.DeviceSize(capacity), vk.BUFFER_USAGE_TRANSFER_SRC_BIT,
				vk.MEMORY_PROPERTY_HOST_VISIBLE_BIT|vk.MEMORY_PROPERTY_HOST_COHERENT_BIT)
			if err != nil {
				return attachment{}, err
			}
			mapped, err := batch.staging.memory.bytes()
			if err != nil {
				batch.staging.close(d)
				return attachment{}, fmt.Errorf("map Vulkan upload batch: %w", err)
			}
			batch.mapped = mapped[:capacity]
		}
	}
	batch.used = start + size
	bytes := batch.mapped[start:batch.used]
	for i, level := range levels {
		regions[i].BufferOffset += vk.DeviceSize(start)
		bytes = bytes[copy(bytes, level):]
	}
	entry := &uploadedImage{image: image, pending: true}
	batch.copies = append(batch.copies, textureCopy{entry, subresources, regions})
	image.upload = entry
	return image, nil
}

func (b *textureUploadBatch) record(cmd vk.CommandBuffer) {
	if len(b.copies) == 0 {
		return
	}
	before := make([]vk.ImageMemoryBarrier2, 0, len(b.copies))
	after := make([]vk.ImageMemoryBarrier2, 0, len(b.copies))
	for _, c := range b.copies {
		if !c.target.retired {
			a, z := uploadBarriers(c.target.image, c.subresources)
			before, after = append(before, a), append(after, z)
		}
	}
	if len(before) == 0 {
		return
	}
	vk.CmdPipelineBarrier2(cmd, &vk.DependencyInfo{PImageMemoryBarriers: before})
	for _, c := range b.copies {
		if !c.target.retired {
			vk.CmdCopyBufferToImage(cmd, b.staging.buffer, c.target.image.image, vk.IMAGE_LAYOUT_TRANSFER_DST_OPTIMAL, c.regions)
		}
	}
	vk.CmdPipelineBarrier2(cmd, &vk.DependencyInfo{PImageMemoryBarriers: after})
}

func (b *textureUploadBatch) complete(d *Device) {
	if b.staging.buffer == 0 {
		return
	}
	for _, c := range b.copies {
		c.target.pending = false
		if c.target.retired {
			c.target.image.close(d)
		}
	}
	clear(b.copies)
	b.copies, b.used = b.copies[:0], 0
	if len(b.mapped) <= textureUploadBudget && len(d.freeUploads) < 3 {
		d.freeUploads = append(d.freeUploads, *b)
	} else {
		b.close(d)
	}
	*b = textureUploadBatch{}
}

func (b *textureUploadBatch) close(d *Device) {
	b.staging.close(d)
}
