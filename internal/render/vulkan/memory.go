package vulkan

import (
	"fmt"

	vk "github.com/bbredesen/go-vk"
)

type allocation struct {
	size   vk.DeviceSize
	buffer vk.Buffer
	memory memoryRef
	staged bool // device memory written through staging
}

func (d *Device) newBuffer(size vk.DeviceSize, usage vk.BufferUsageFlags, flags vk.MemoryPropertyFlags) (allocation, error) {
	a := allocation{size: size}
	var err error
	a.buffer, err = vk.CreateBuffer(d.logical, &vk.BufferCreateInfo{
		Size: size, Usage: usage, SharingMode: vk.SHARING_MODE_EXCLUSIVE,
	}, nil)
	if err != nil {
		return allocation{}, fmt.Errorf("create Vulkan buffer: %w", err)
	}
	a.memory, err = d.allocate(vk.GetBufferMemoryRequirements(d.logical, a.buffer), flags, false)
	if err == nil {
		err = vk.BindBufferMemory(d.logical, a.buffer, a.memory.block.memory, vk.DeviceSize(a.memory.offset))
	}
	if err != nil {
		a.close(d)
		return allocation{}, fmt.Errorf("bind Vulkan buffer memory: %w", err)
	}
	return a, nil
}

func (a *allocation) close(d *Device) {
	if a.staged {
		// Unsubmitted copies are dropped; submitted ones finish before the
		// latest presentation fence.
		d.geometry.drop(a.buffer)
		buffer := *a
		buffer.staged = false
		d.retireBuffer(buffer)
		*a = allocation{}
		return
	}
	if a.buffer != 0 {
		vk.DestroyBuffer(d.logical, a.buffer, nil)
	}
	if a.memory.valid() {
		d.free(a.memory)
	}
	*a = allocation{}
}

type attachment struct {
	image  vk.Image
	memory memoryRef
	view   vk.ImageView
	upload *uploadedImage
}

func (d *Device) newAttachment(extent vk.Extent3D, format vk.Format, usage vk.ImageUsageFlags, aspect vk.ImageAspectFlags) (attachment, error) {
	return d.newImage(extent, format, usage, subresources(aspect))
}

func (d *Device) newImage(extent vk.Extent3D, format vk.Format, usage vk.ImageUsageFlags, levels vk.ImageSubresourceRange) (attachment, error) {
	return d.newImageSamples(extent, format, usage, levels, vk.SAMPLE_COUNT_1_BIT)
}

func (d *Device) newImageSamples(extent vk.Extent3D, format vk.Format, usage vk.ImageUsageFlags, levels vk.ImageSubresourceRange, samples vk.SampleCountFlagBits) (attachment, error) {
	var a attachment
	var err error
	a.image, err = vk.CreateImage(d.logical, &vk.ImageCreateInfo{
		ImageType: vk.IMAGE_TYPE_2D, Format: format, Extent: extent, MipLevels: levels.LevelCount, ArrayLayers: 1,
		Samples: samples, Tiling: vk.IMAGE_TILING_OPTIMAL, Usage: usage,
		SharingMode: vk.SHARING_MODE_EXCLUSIVE, InitialLayout: vk.IMAGE_LAYOUT_UNDEFINED,
	}, nil)
	if err != nil {
		return attachment{}, fmt.Errorf("create Vulkan image: %w", err)
	}
	a.memory, err = d.allocate(vk.GetImageMemoryRequirements(d.logical, a.image), vk.MEMORY_PROPERTY_DEVICE_LOCAL_BIT, true)
	if err == nil {
		err = vk.BindImageMemory(d.logical, a.image, a.memory.block.memory, vk.DeviceSize(a.memory.offset))
	}
	if err == nil {
		a.view, err = vk.CreateImageView(d.logical, &vk.ImageViewCreateInfo{
			Image: a.image, ViewType: vk.IMAGE_VIEW_TYPE_2D, Format: format, SubresourceRange: levels,
		}, nil)
	}
	if err != nil {
		a.close(d)
		return attachment{}, fmt.Errorf("allocate Vulkan image storage or view: %w", err)
	}
	return a, nil
}

func (a *attachment) close(d *Device) {
	if a.upload != nil && a.upload.pending {
		a.upload.retired = true
		*a = attachment{}
		return
	}
	if a.view != 0 {
		vk.DestroyImageView(d.logical, a.view, nil)
	}
	if a.image != 0 {
		vk.DestroyImage(d.logical, a.image, nil)
	}
	if a.memory.valid() {
		d.free(a.memory)
	}
	*a = attachment{}
}

func subresources(aspect vk.ImageAspectFlags) vk.ImageSubresourceRange {
	return vk.ImageSubresourceRange{AspectMask: aspect, LevelCount: 1, LayerCount: 1}
}
