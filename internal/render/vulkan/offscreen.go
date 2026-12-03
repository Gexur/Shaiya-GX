package vulkan

import (
	"fmt"
	"image"
	"math"

	vk "github.com/bbredesen/go-vk"
)

const colorFormat = vk.FORMAT_R8G8B8A8_UNORM

var depthResolveTarget = colorAccess{vk.IMAGE_LAYOUT_DEPTH_STENCIL_ATTACHMENT_OPTIMAL,
	depthStages | vk.PIPELINE_STAGE_2_COLOR_ATTACHMENT_OUTPUT_BIT,
	vk.ACCESS_2_DEPTH_STENCIL_ATTACHMENT_READ_BIT | vk.ACCESS_2_DEPTH_STENCIL_ATTACHMENT_WRITE_BIT |
		vk.ACCESS_2_COLOR_ATTACHMENT_WRITE_BIT}

type offscreen struct {
	samples          vk.SampleCountFlagBits
	msColor, msDepth attachment
	device           *Device
	width, height    uint32
	depthFormat      vk.Format
	color, depth     attachment
	readback         allocation
}

func (d *Device) newOffscreen(width, height uint32) (*offscreen, error) {
	return d.newOffscreenSamples(width, height, vk.SAMPLE_COUNT_1_BIT, false)
}

func (d *Device) newOffscreenSamples(width, height uint32, samples vk.SampleCountFlagBits, preferD24 bool) (*offscreen, error) {
	limits := vk.GetPhysicalDeviceProperties(d.physical).Limits
	if width == 0 || height == 0 || width > limits.MaxFramebufferWidth || height > limits.MaxFramebufferHeight {
		return nil, fmt.Errorf("unsupported Vulkan framebuffer dimensions %dx%d", width, height)
	}
	t := &offscreen{device: d, width: width, height: height, samples: vk.SAMPLE_COUNT_1_BIT}
	depthFormats := [2]vk.Format{vk.FORMAT_D32_SFLOAT, vk.FORMAT_X8_D24_UNORM_PACK32}
	if preferD24 {
		depthFormats[0], depthFormats[1] = depthFormats[1], depthFormats[0]
	}
	for _, format := range depthFormats {
		const modes = vk.FORMAT_FEATURE_DEPTH_STENCIL_ATTACHMENT_BIT | vk.FORMAT_FEATURE_SAMPLED_IMAGE_BIT |
			vk.FORMAT_FEATURE_TRANSFER_SRC_BIT | vk.FORMAT_FEATURE_TRANSFER_DST_BIT
		if vk.GetPhysicalDeviceFormatProperties(d.physical, format).OptimalTilingFeatures&modes == modes &&
			d.sampleCounts(format)&vk.SampleCountFlags(samples) != 0 {
			t.depthFormat = format
			break
		}
	}
	if t.depthFormat == vk.FORMAT_UNDEFINED {
		return nil, fmt.Errorf("Vulkan adapter lacks a supported depth attachment format")
	}
	extent := vk.Extent3D{Width: width, Height: height, Depth: 1}
	var err error
	t.color, err = d.newAttachment(extent, colorFormat,
		vk.IMAGE_USAGE_COLOR_ATTACHMENT_BIT|vk.IMAGE_USAGE_TRANSFER_SRC_BIT|vk.IMAGE_USAGE_TRANSFER_DST_BIT|vk.IMAGE_USAGE_SAMPLED_BIT, vk.IMAGE_ASPECT_COLOR_BIT)
	if err == nil {
		t.depth, err = d.newAttachment(extent, t.depthFormat,
			vk.IMAGE_USAGE_DEPTH_STENCIL_ATTACHMENT_BIT|vk.IMAGE_USAGE_TRANSFER_SRC_BIT|vk.IMAGE_USAGE_TRANSFER_DST_BIT|vk.IMAGE_USAGE_SAMPLED_BIT, vk.IMAGE_ASPECT_DEPTH_BIT)
	}
	if err == nil {
		t.readback, err = d.newBuffer(vk.DeviceSize(width)*vk.DeviceSize(height)*4,
			vk.BUFFER_USAGE_TRANSFER_DST_BIT, vk.MEMORY_PROPERTY_HOST_VISIBLE_BIT|vk.MEMORY_PROPERTY_HOST_COHERENT_BIT)
	}
	if err == nil {
		err = t.setSamples(samples)
	}
	if err != nil {
		t.close()
		return nil, err
	}
	return t, nil
}

func (d *Device) sampleCounts(depthFormat vk.Format) vk.SampleCountFlags {
	color, _ := vk.GetPhysicalDeviceImageFormatProperties(d.physical, colorFormat,
		vk.IMAGE_TYPE_2D, vk.IMAGE_TILING_OPTIMAL, vk.IMAGE_USAGE_COLOR_ATTACHMENT_BIT, 0)
	depth, _ := vk.GetPhysicalDeviceImageFormatProperties(d.physical, depthFormat,
		vk.IMAGE_TYPE_2D, vk.IMAGE_TILING_OPTIMAL, vk.IMAGE_USAGE_DEPTH_STENCIL_ATTACHMENT_BIT, 0)
	return color.SampleCounts & depth.SampleCounts
}

func (t *offscreen) setSamples(samples vk.SampleCountFlagBits) error {
	if t.samples == samples {
		return nil
	}
	var color, depth attachment
	if samples != vk.SAMPLE_COUNT_1_BIT {
		extent := vk.Extent3D{Width: t.width, Height: t.height, Depth: 1}
		var err error
		color, err = t.device.newImageSamples(extent, colorFormat,
			vk.IMAGE_USAGE_COLOR_ATTACHMENT_BIT, subresources(vk.IMAGE_ASPECT_COLOR_BIT), samples)
		if err != nil {
			return err
		}
		depth, err = t.device.newImageSamples(extent, t.depthFormat,
			vk.IMAGE_USAGE_DEPTH_STENCIL_ATTACHMENT_BIT, subresources(vk.IMAGE_ASPECT_DEPTH_BIT), samples)
		if err != nil {
			color.close(t.device)
			return err
		}
	}
	t.msColor.close(t.device)
	t.msDepth.close(t.device)
	t.msColor, t.msDepth, t.samples = color, depth, samples
	return nil
}

func (t *offscreen) close() {
	t.msDepth.close(t.device)
	t.msColor.close(t.device)
	t.readback.close(t.device)
	t.depth.close(t.device)
	t.color.close(t.device)
}

func (t *offscreen) capture(clear [4]float32, draw func(vk.CommandBuffer)) (*image.NRGBA, error) {
	return t.captureWithDepth(clear, 1, draw)
}

func (t *offscreen) captureWithDepth(clear [4]float32, depth float32, draw func(vk.CommandBuffer)) (*image.NRGBA, error) {
	return t.captureCommands(func(cmd vk.CommandBuffer) vk.Image {
		t.begin(cmd, clear, depth)
		if draw != nil {
			draw(cmd)
		}
		vk.CmdEndRendering(cmd)
		return t.color.image
	})
}

func (t *offscreen) captureCommands(record func(vk.CommandBuffer) vk.Image) (*image.NRGBA, error) {
	d := t.device
	if err := d.execute(func(cmd vk.CommandBuffer) {
		t.copyToBuffer(cmd, record(cmd))
	}); err != nil {
		return nil, err
	}
	return t.readPixels()
}

func (t *offscreen) readPixels() (*image.NRGBA, error) {
	pixels := image.NewNRGBA(image.Rect(0, 0, int(t.width), int(t.height)))
	data, err := t.readback.memory.bytes()
	if err != nil {
		return nil, fmt.Errorf("map Vulkan frame readback: %w", err)
	}
	// Match the GL renderer's coordinates inside every pass. Its row zero
	// is the bottom row, so reverse the rows at the screenshot boundary.
	raw := data[:len(pixels.Pix)]
	stride := pixels.Stride
	for y := 0; y < int(t.height); y++ {
		source := (int(t.height) - 1 - y) * stride
		copy(pixels.Pix[y*stride:(y+1)*stride], raw[source:source+stride])
	}
	return pixels, nil
}

func (t *offscreen) begin(cmd vk.CommandBuffer, clear [4]float32, depth float32) {
	t.beginWithColor(cmd, clear, depth, false)
}

func (t *offscreen) beginWithColor(cmd vk.CommandBuffer, clear [4]float32, depth float32, sampled bool) {
	from := colorUndefined
	if sampled {
		// A later camera pass in the stream can have sampled this cached image.
		from.stage = vk.PIPELINE_STAGE_2_FRAGMENT_SHADER_BIT | vk.PIPELINE_STAGE_2_COLOR_ATTACHMENT_OUTPUT_BIT
		from.access = vk.ACCESS_2_SHADER_SAMPLED_READ_BIT | vk.ACCESS_2_COLOR_ATTACHMENT_WRITE_BIT
	}
	transitionColor(cmd, t.color.image, from, colorTarget)
	if t.msColor.image != 0 {
		transitionDepth(cmd, t.depth.image, colorUndefined, depthResolveTarget)
		transitionColor(cmd, t.msColor.image, colorUndefined, colorTarget)
		transitionDepth(cmd, t.msDepth.image, colorUndefined, depthTarget)
	} else {
		transitionDepth(cmd, t.depth.image, colorUndefined, depthTarget)
	}
	t.beginRendering(cmd, vk.ATTACHMENT_LOAD_OP_CLEAR, clear, depth, t.msColor.view != 0)
}

func (t *offscreen) resume(cmd vk.CommandBuffer) {
	transitionDepth(cmd, t.depth.image, depthTarget, depthTarget)
	t.beginRendering(cmd, vk.ATTACHMENT_LOAD_OP_LOAD, [4]float32{}, 0, false)
}

func (t *offscreen) endMultisample(cmd vk.CommandBuffer) {
	vk.CmdEndRendering(cmd)
	transitionColor(cmd, t.color.image, colorTarget, colorTarget)
	transitionDepth(cmd, t.depth.image, depthResolveTarget, depthTarget)
	t.beginRendering(cmd, vk.ATTACHMENT_LOAD_OP_LOAD, [4]float32{}, 0, false)
}

func (t *offscreen) resumeScene(cmd vk.CommandBuffer) {
	if t.msColor.image == 0 {
		t.resume(cmd)
		return
	}
	transitionColor(cmd, t.msColor.image, colorTarget, colorTarget)
	transitionDepth(cmd, t.msDepth.image, depthTarget, depthTarget)
	transitionDepth(cmd, t.depth.image, depthResolveTarget, depthResolveTarget)
	t.beginRendering(cmd, vk.ATTACHMENT_LOAD_OP_LOAD, [4]float32{}, 0, true)
}

func (t *offscreen) beginRendering(cmd vk.CommandBuffer, load vk.AttachmentLoadOp, clear [4]float32, depth float32, multisample bool) {
	var color vk.ClearColorValue
	color.AsTypeFloat32(clear)
	var colorClear, depthClear vk.ClearValue
	colorClear.AsColor(color)
	depthClear.AsDepthStencil(vk.ClearDepthStencilValue{Depth: depth})
	colorAttachment := vk.RenderingAttachmentInfo{
		ImageView: t.color.view, ImageLayout: vk.IMAGE_LAYOUT_COLOR_ATTACHMENT_OPTIMAL,
		LoadOp: load, StoreOp: vk.ATTACHMENT_STORE_OP_STORE, ClearValue: colorClear,
	}
	depthAttachment := vk.RenderingAttachmentInfo{
		ImageView: t.depth.view, ImageLayout: depthTarget.layout,
		LoadOp: load, StoreOp: vk.ATTACHMENT_STORE_OP_STORE, ClearValue: depthClear,
	}
	if multisample {
		colorAttachment.ImageView = t.msColor.view
		colorAttachment.ResolveMode = vk.RESOLVE_MODE_AVERAGE_BIT
		colorAttachment.ResolveImageView = t.color.view
		colorAttachment.ResolveImageLayout = vk.IMAGE_LAYOUT_COLOR_ATTACHMENT_OPTIMAL
		depthAttachment.ImageView = t.msDepth.view
		depthAttachment.ResolveMode = vk.RESOLVE_MODE_SAMPLE_ZERO_BIT
		depthAttachment.ResolveImageView = t.depth.view
		depthAttachment.ResolveImageLayout = depthTarget.layout
	}
	vk.CmdBeginRendering(cmd, &vk.RenderingInfo{
		RenderArea:        vk.Rect2D{Extent: vk.Extent2D{Width: t.width, Height: t.height}},
		LayerCount:        1,
		PColorAttachments: []vk.RenderingAttachmentInfo{colorAttachment},
		PDepthAttachment:  &depthAttachment,
	})
}

func (t *offscreen) copyToBuffer(cmd vk.CommandBuffer, source vk.Image) {
	vk.CmdPipelineBarrier2(cmd, &vk.DependencyInfo{PImageMemoryBarriers: []vk.ImageMemoryBarrier2{{
		SrcStageMask: vk.PIPELINE_STAGE_2_COLOR_ATTACHMENT_OUTPUT_BIT, SrcAccessMask: vk.ACCESS_2_COLOR_ATTACHMENT_WRITE_BIT,
		DstStageMask: vk.PIPELINE_STAGE_2_COPY_BIT, DstAccessMask: vk.ACCESS_2_TRANSFER_READ_BIT,
		OldLayout: vk.IMAGE_LAYOUT_COLOR_ATTACHMENT_OPTIMAL, NewLayout: vk.IMAGE_LAYOUT_TRANSFER_SRC_OPTIMAL,
		SrcQueueFamilyIndex: math.MaxUint32, DstQueueFamilyIndex: math.MaxUint32,
		Image: source, SubresourceRange: subresources(vk.IMAGE_ASPECT_COLOR_BIT),
	}}})
	vk.CmdCopyImageToBuffer(cmd, source, vk.IMAGE_LAYOUT_TRANSFER_SRC_OPTIMAL, t.readback.buffer, []vk.BufferImageCopy{{
		ImageSubresource: vk.ImageSubresourceLayers{AspectMask: vk.IMAGE_ASPECT_COLOR_BIT, LayerCount: 1},
		ImageExtent:      vk.Extent3D{Width: t.width, Height: t.height, Depth: 1},
	}})
	vk.CmdPipelineBarrier2(cmd, &vk.DependencyInfo{PBufferMemoryBarriers: []vk.BufferMemoryBarrier2{{
		SrcStageMask: vk.PIPELINE_STAGE_2_COPY_BIT, SrcAccessMask: vk.ACCESS_2_TRANSFER_WRITE_BIT,
		DstStageMask: vk.PIPELINE_STAGE_2_HOST_BIT, DstAccessMask: vk.ACCESS_2_HOST_READ_BIT,
		SrcQueueFamilyIndex: math.MaxUint32, DstQueueFamilyIndex: math.MaxUint32,
		Buffer: t.readback.buffer, Size: vk.DeviceSize(t.width) * vk.DeviceSize(t.height) * 4,
	}}})
}

// upscale copies the resolved scene into the full-size color and depth targets.
// The UI and depth tests for nameplates then use native framebuffer coordinates.
func (t *offscreen) upscale(cmd vk.CommandBuffer, source *offscreen) {
	transitionColor(cmd, source.color.image, colorTarget, colorBlitSrc)
	transitionColor(cmd, t.color.image, colorUndefined, colorBlitDst)
	transitionDepth(cmd, source.depth.image, depthTarget, colorBlitSrc)
	transitionDepth(cmd, t.depth.image, colorUndefined, colorBlitDst)
	blit := func(from, to vk.Image, aspect vk.ImageAspectFlags, filter vk.Filter) {
		layers := vk.ImageSubresourceLayers{AspectMask: aspect, LayerCount: 1}
		vk.CmdBlitImage(cmd, from, colorBlitSrc.layout, to, colorBlitDst.layout, []vk.ImageBlit{{
			SrcSubresource: layers, DstSubresource: layers,
			SrcOffsets: [2]vk.Offset3D{{}, {X: int32(source.width), Y: int32(source.height), Z: 1}},
			DstOffsets: [2]vk.Offset3D{{}, {X: int32(t.width), Y: int32(t.height), Z: 1}},
		}}, filter)
	}
	blit(source.color.image, t.color.image, vk.IMAGE_ASPECT_COLOR_BIT, vk.FILTER_LINEAR)
	blit(source.depth.image, t.depth.image, vk.IMAGE_ASPECT_DEPTH_BIT, vk.FILTER_NEAREST)
	transitionColor(cmd, t.color.image, colorBlitDst, colorTarget)
	transitionDepth(cmd, t.depth.image, colorBlitDst, depthTarget)
	t.beginRendering(cmd, vk.ATTACHMENT_LOAD_OP_LOAD, [4]float32{}, 0, false)
}
