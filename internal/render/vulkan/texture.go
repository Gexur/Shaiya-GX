package vulkan

import (
	"fmt"
	"math"
	"math/bits"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	vk "github.com/bbredesen/go-vk"
)

func (d *Device) uploadRGBA(width, height uint32, pixels []byte) (attachment, error) {
	return d.uploadImage(width, height, colorFormat, 0, [][]byte{pixels})
}

func (d *Device) NewTerrainBitsTexture(side uint32, blocks []byte) (*SpriteTexture, error) {
	image, err := d.uploadImage(side, side, vk.FORMAT_R8_UINT, 0, [][]byte{blocks})
	if err != nil {
		return nil, err
	}
	return &SpriteTexture{device: d, image: image}, nil
}

func (d *Device) uploadDDS(data *img.DDS) (attachment, error) {
	format, block := colorFormat, 0
	if data.Format != img.FormatRGBA && d.bc {
		switch data.Format {
		case img.FormatDXT1:
			format, block = vk.FORMAT_BC1_RGBA_UNORM_BLOCK, 8
		case img.FormatDXT3:
			format, block = vk.FORMAT_BC2_UNORM_BLOCK, 16
		case img.FormatDXT5:
			format, block = vk.FORMAT_BC3_UNORM_BLOCK, 16
		}
		const required = vk.FORMAT_FEATURE_SAMPLED_IMAGE_BIT |
			vk.FORMAT_FEATURE_SAMPLED_IMAGE_FILTER_LINEAR_BIT | vk.FORMAT_FEATURE_TRANSFER_DST_BIT
		supported := vk.GetPhysicalDeviceFormatProperties(d.physical, format).OptimalTilingFeatures
		if supported&required != required {
			format, block = colorFormat, 0
		}
	}
	levels := data.Levels
	if block == 0 && data.Format != img.FormatRGBA {
		levels = make([][]byte, len(data.Levels))
		for i := range levels {
			pixels, err := data.LevelRGBA(i)
			if err != nil {
				return attachment{}, fmt.Errorf("decode texture level %d: %w", i, err)
			}
			levels[i] = pixels
		}
	}
	return d.uploadImage(uint32(data.W), uint32(data.H), format, block, levels)
}

func (d *Device) uploadImage(width, height uint32, format vk.Format, block int, levels [][]byte) (attachment, error) {
	limit := vk.GetPhysicalDeviceProperties(d.physical).Limits.MaxImageDimension2D
	if width == 0 || height == 0 || width > limit || height > limit || len(levels) == 0 || len(levels) > bits.Len32(max(width, height)) {
		return attachment{}, fmt.Errorf("invalid Vulkan texture dimensions (%dx%d, %d levels)", width, height, len(levels))
	}
	regions := make([]vk.BufferImageCopy, len(levels))
	var size int
	for i, level := range levels {
		w, h := max(width>>i, 1), max(height>>i, 1)
		wantBytes := uint64(w) * uint64(h) * 4
		if format == vk.FORMAT_R8_UINT {
			wantBytes = uint64(w) * uint64(h)
		} else if block != 0 {
			wantBytes = uint64((w+3)/4) * uint64((h+3)/4) * uint64(block)
		}
		if uint64(len(level)) != wantBytes || len(level) > math.MaxInt-size {
			return attachment{}, fmt.Errorf("invalid Vulkan texture level %d (%dx%d, %d bytes)", i, w, h, len(level))
		}
		regions[i] = vk.BufferImageCopy{
			BufferOffset: vk.DeviceSize(size),
			ImageSubresource: vk.ImageSubresourceLayers{
				AspectMask: vk.IMAGE_ASPECT_COLOR_BIT, MipLevel: uint32(i), LayerCount: 1,
			},
			ImageExtent: vk.Extent3D{Width: w, Height: h, Depth: 1},
		}
		size += len(level)
	}
	extent := vk.Extent3D{Width: width, Height: height, Depth: 1}
	rangeOfLevels := subresources(vk.IMAGE_ASPECT_COLOR_BIT)
	rangeOfLevels.LevelCount = uint32(len(levels))
	tex, err := d.newImage(extent, format, vk.IMAGE_USAGE_TRANSFER_DST_BIT|vk.IMAGE_USAGE_SAMPLED_BIT, rangeOfLevels)
	if err != nil {
		return attachment{}, err
	}
	if d.batchTextures {
		batched, err := d.stageTexture(tex, rangeOfLevels, size, levels, regions)
		if err != nil {
			tex.close(d)
		}
		return batched, err
	}
	staging, err := d.newBuffer(vk.DeviceSize(size), vk.BUFFER_USAGE_TRANSFER_SRC_BIT,
		vk.MEMORY_PROPERTY_HOST_VISIBLE_BIT|vk.MEMORY_PROPERTY_HOST_COHERENT_BIT)
	if err != nil {
		tex.close(d)
		return attachment{}, err
	}
	defer staging.close(d)
	mapped, err := staging.memory.bytes()
	if err != nil {
		tex.close(d)
		return attachment{}, fmt.Errorf("map Vulkan texture upload: %w", err)
	}
	dst := mapped[:size]
	for _, level := range levels {
		dst = dst[copy(dst, level):]
	}
	if err := d.execute(func(cmd vk.CommandBuffer) {
		before, after := uploadBarriers(tex, rangeOfLevels)
		vk.CmdPipelineBarrier2(cmd, &vk.DependencyInfo{PImageMemoryBarriers: []vk.ImageMemoryBarrier2{before}})
		vk.CmdCopyBufferToImage(cmd, staging.buffer, tex.image, vk.IMAGE_LAYOUT_TRANSFER_DST_OPTIMAL, regions)
		vk.CmdPipelineBarrier2(cmd, &vk.DependencyInfo{PImageMemoryBarriers: []vk.ImageMemoryBarrier2{after}})
	}); err != nil {
		tex.close(d)
		return attachment{}, err
	}
	return tex, nil
}

func uploadBarriers(image attachment, levels vk.ImageSubresourceRange) (before, after vk.ImageMemoryBarrier2) {
	before = vk.ImageMemoryBarrier2{
		DstStageMask: vk.PIPELINE_STAGE_2_COPY_BIT, DstAccessMask: vk.ACCESS_2_TRANSFER_WRITE_BIT,
		OldLayout: vk.IMAGE_LAYOUT_UNDEFINED, NewLayout: vk.IMAGE_LAYOUT_TRANSFER_DST_OPTIMAL,
		SrcQueueFamilyIndex: math.MaxUint32, DstQueueFamilyIndex: math.MaxUint32,
		Image: image.image, SubresourceRange: levels,
	}
	after = vk.ImageMemoryBarrier2{
		SrcStageMask: vk.PIPELINE_STAGE_2_COPY_BIT, SrcAccessMask: vk.ACCESS_2_TRANSFER_WRITE_BIT,
		DstStageMask: vk.PIPELINE_STAGE_2_FRAGMENT_SHADER_BIT, DstAccessMask: vk.ACCESS_2_SHADER_SAMPLED_READ_BIT,
		OldLayout: vk.IMAGE_LAYOUT_TRANSFER_DST_OPTIMAL, NewLayout: vk.IMAGE_LAYOUT_SHADER_READ_ONLY_OPTIMAL,
		SrcQueueFamilyIndex: math.MaxUint32, DstQueueFamilyIndex: math.MaxUint32,
		Image: image.image, SubresourceRange: levels,
	}
	return
}
