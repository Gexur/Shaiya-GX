package vulkan

import (
	"encoding/binary"
	"fmt"
	"math"

	vk "github.com/bbredesen/go-vk"
)

const depthStages = vk.PIPELINE_STAGE_2_EARLY_FRAGMENT_TESTS_BIT | vk.PIPELINE_STAGE_2_LATE_FRAGMENT_TESTS_BIT

type nameDepth struct {
	device  *Device
	texture attachment
	sampler vk.Sampler
	point   allocation
	hover   allocation
}

func newNameDepth(target *offscreen) (*nameDepth, error) {
	d := target.device
	n := &nameDepth{device: d}
	size := vk.Extent3D{Width: target.width, Height: target.height, Depth: 1}
	var err error
	n.texture, err = d.newAttachment(size, target.depthFormat,
		vk.IMAGE_USAGE_SAMPLED_BIT|vk.IMAGE_USAGE_TRANSFER_SRC_BIT|vk.IMAGE_USAGE_TRANSFER_DST_BIT, vk.IMAGE_ASPECT_DEPTH_BIT)
	if err == nil {
		n.sampler, err = vk.CreateSampler(d.logical, &vk.SamplerCreateInfo{}, nil)
	}
	if err != nil {
		n.close()
		return nil, fmt.Errorf("create Vulkan annotation depth: %w", err)
	}
	return n, nil
}

func (n *nameDepth) close() {
	n.point.close(n.device)
	n.hover.close(n.device)
	if n.sampler != 0 {
		vk.DestroySampler(n.device.logical, n.sampler, nil)
	}
	n.texture.close(n.device)
}

func (n *nameDepth) descriptor() vk.DescriptorImageInfo {
	return vk.DescriptorImageInfo{
		Sampler: n.sampler, ImageView: n.texture.view, ImageLayout: vk.IMAGE_LAYOUT_SHADER_READ_ONLY_OPTIMAL,
	}
}

var (
	depthTarget = colorAccess{vk.IMAGE_LAYOUT_DEPTH_STENCIL_ATTACHMENT_OPTIMAL, depthStages,
		vk.ACCESS_2_DEPTH_STENCIL_ATTACHMENT_READ_BIT | vk.ACCESS_2_DEPTH_STENCIL_ATTACHMENT_WRITE_BIT}
	depthCopySrc = colorAccess{vk.IMAGE_LAYOUT_TRANSFER_SRC_OPTIMAL, vk.PIPELINE_STAGE_2_COPY_BIT, vk.ACCESS_2_TRANSFER_READ_BIT}
	depthCopyDst = colorAccess{vk.IMAGE_LAYOUT_TRANSFER_DST_OPTIMAL, vk.PIPELINE_STAGE_2_COPY_BIT, vk.ACCESS_2_TRANSFER_WRITE_BIT}
)

func transitionDepth(cmd vk.CommandBuffer, image vk.Image, from, to colorAccess) {
	vk.CmdPipelineBarrier2(cmd, &vk.DependencyInfo{PImageMemoryBarriers: []vk.ImageMemoryBarrier2{{
		SrcStageMask: from.stage, SrcAccessMask: from.access,
		DstStageMask: to.stage, DstAccessMask: to.access, OldLayout: from.layout, NewLayout: to.layout,
		SrcQueueFamilyIndex: math.MaxUint32, DstQueueFamilyIndex: math.MaxUint32,
		Image: image, SubresourceRange: subresources(vk.IMAGE_ASPECT_DEPTH_BIT),
	}}})
}

func (n *nameDepth) capture(cmd vk.CommandBuffer, target *offscreen, hover vk.Rect2D) {
	vk.CmdEndRendering(cmd)
	transitionDepth(cmd, target.depth.image, depthTarget, depthCopySrc)
	transitionDepth(cmd, n.texture.image, colorUndefined, depthCopyDst)
	layers := vk.ImageSubresourceLayers{AspectMask: vk.IMAGE_ASPECT_DEPTH_BIT, LayerCount: 1}
	vk.CmdCopyImage(cmd, target.depth.image, depthCopySrc.layout, n.texture.image, depthCopyDst.layout, []vk.ImageCopy{{
		SrcSubresource: layers, DstSubresource: layers,
		Extent: vk.Extent3D{Width: target.width, Height: target.height, Depth: 1},
	}})
	if hover.Extent.Width != 0 {
		vk.CmdCopyImageToBuffer(cmd, target.depth.image, depthCopySrc.layout, n.hover.buffer, []vk.BufferImageCopy{{
			ImageSubresource: layers,
			ImageOffset:      vk.Offset3D{X: hover.Offset.X, Y: hover.Offset.Y},
			ImageExtent:      vk.Extent3D{Width: hover.Extent.Width, Height: hover.Extent.Height, Depth: 1},
		}})
		depthHostBarrier(cmd, n.hover.buffer, vk.DeviceSize(hover.Extent.Width*hover.Extent.Height*4))
	}
	transitionDepth(cmd, n.texture.image, depthCopyDst, colorSample)
	transitionDepth(cmd, target.depth.image, depthCopySrc, depthTarget)
	transitionColor(cmd, target.color.image, colorTarget, colorTarget)
	target.beginRendering(cmd, vk.ATTACHMENT_LOAD_OP_LOAD, [4]float32{}, 0, false)
}

func (n *nameDepth) readPoint(target *offscreen, x, y int) (float32, error) {
	d := n.device
	if n.point.buffer == 0 {
		var err error
		n.point, err = d.newBuffer(4, vk.BUFFER_USAGE_TRANSFER_DST_BIT,
			vk.MEMORY_PROPERTY_HOST_VISIBLE_BIT|vk.MEMORY_PROPERTY_HOST_COHERENT_BIT)
		if err != nil {
			return 0, err
		}
	}
	if err := d.execute(func(cmd vk.CommandBuffer) {
		transitionDepth(cmd, n.texture.image, colorSample, depthCopySrc)
		vk.CmdCopyImageToBuffer(cmd, n.texture.image, depthCopySrc.layout, n.point.buffer, []vk.BufferImageCopy{{
			ImageSubresource: vk.ImageSubresourceLayers{AspectMask: vk.IMAGE_ASPECT_DEPTH_BIT, LayerCount: 1},
			ImageOffset:      vk.Offset3D{X: int32(x), Y: int32(target.height-1) - int32(y)},
			ImageExtent:      vk.Extent3D{Width: 1, Height: 1, Depth: 1},
		}})
		transitionDepth(cmd, n.texture.image, depthCopySrc, colorSample)
		depthHostBarrier(cmd, n.point.buffer, 4)
	}); err != nil {
		return 0, err
	}
	return n.hostDepth(n.point, target.depthFormat, 0)
}

func (n *nameDepth) initHover() error {
	if n.hover.buffer != 0 {
		return nil
	}
	var err error
	n.hover, err = n.device.newBuffer(9*9*4, vk.BUFFER_USAGE_TRANSFER_DST_BIT,
		vk.MEMORY_PROPERTY_HOST_VISIBLE_BIT|vk.MEMORY_PROPERTY_HOST_COHERENT_BIT)
	return err
}

func depthHostBarrier(cmd vk.CommandBuffer, buffer vk.Buffer, size vk.DeviceSize) {
	vk.CmdPipelineBarrier2(cmd, &vk.DependencyInfo{PBufferMemoryBarriers: []vk.BufferMemoryBarrier2{{
		SrcStageMask: vk.PIPELINE_STAGE_2_COPY_BIT, SrcAccessMask: vk.ACCESS_2_TRANSFER_WRITE_BIT,
		DstStageMask: vk.PIPELINE_STAGE_2_HOST_BIT, DstAccessMask: vk.ACCESS_2_HOST_READ_BIT,
		SrcQueueFamilyIndex: math.MaxUint32, DstQueueFamilyIndex: math.MaxUint32,
		Buffer: buffer, Size: size,
	}}})
}

func (n *nameDepth) hostDepth(buffer allocation, format vk.Format, offset int) (float32, error) {
	mapped, err := buffer.memory.bytes()
	if err != nil {
		return 0, err
	}
	bits := binary.NativeEndian.Uint32(mapped[offset:])
	if format == vk.FORMAT_X8_D24_UNORM_PACK32 {
		return float32(bits&0xffffff) / 0xffffff, nil
	}
	return math.Float32frombits(bits), nil
}
