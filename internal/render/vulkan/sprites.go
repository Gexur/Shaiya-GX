package vulkan

import (
	"fmt"
	"math"
	"slices"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/shaders"
	vk "github.com/bbredesen/go-vk"
)

// SpriteVertex is the interleaved vertex used by the GX sprite shader.
type SpriteVertex struct {
	Position, UV [2]float32
	Color        [4]float32
	Label        [2]float32
	TextureSlot  uint32
}

type spriteState struct {
	screen    [2]float32
	scale     float32
	maskMode  int32
	clip      [4]float32
	grayscale int32
	reverseZ  int32
}

const spriteStride = int(unsafe.Sizeof(SpriteVertex{}))
const spriteStateSize = int(unsafe.Sizeof(spriteState{}))
const spriteStages = vk.SHADER_STAGE_VERTEX_BIT | vk.SHADER_STAGE_FRAGMENT_BIT

type SpriteBlend uint8

const (
	SpriteAlpha SpriteBlend = iota
	SpriteAdd
	SpriteAddAlpha
	spriteBlendCount
)

const spriteColorSlots = 8
const spriteSampleCount = spriteColorSlots + 2

type spriteBatch struct {
	vertices []SpriteVertex
	first    uint32
	state    spriteState
	samples  spriteSamples
	blend    SpriteBlend
	colors   int
}

type spriteSamples = [spriteSampleCount]vk.DescriptorImageInfo

type spritePass struct {
	device        *Device
	setLayout     vk.DescriptorSetLayout
	layout        vk.PipelineLayout
	pipelines     [spriteBlendCount]vk.Pipeline
	color, depth  vk.Format
	writeAlpha    bool
	pool          vk.DescriptorPool
	sets          []vk.DescriptorSet
	setCapacity   int
	setLayouts    []vk.DescriptorSetLayout
	sampleSets    map[spriteSamples]int
	uniqueSamples []spriteSamples
	batchSets     []int
	writes        []vk.WriteDescriptorSet
	stream        allocation
	streamBytes   int
}

func (d *Device) newSpritePass(color, depth vk.Format, writeAlpha bool) (*spritePass, error) {
	p := &spritePass{device: d, color: color, depth: depth, writeAlpha: writeAlpha, sampleSets: make(map[spriteSamples]int)}
	bindings := make([]vk.DescriptorSetLayoutBinding, 3)
	for i := range bindings {
		bindings[i] = vk.DescriptorSetLayoutBinding{
			Binding: uint32(i), DescriptorType: vk.DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER,
			DescriptorCount: 1, StageFlags: vk.SHADER_STAGE_FRAGMENT_BIT,
		}
	}
	bindings[0].DescriptorCount = spriteColorSlots
	var err error
	p.setLayout, err = vk.CreateDescriptorSetLayout(d.logical, &vk.DescriptorSetLayoutCreateInfo{PBindings: bindings}, nil)
	if err != nil {
		return nil, fmt.Errorf("create sprite descriptor layout: %w", err)
	}
	p.layout, err = vk.CreatePipelineLayout(d.logical, &vk.PipelineLayoutCreateInfo{
		PSetLayouts:         []vk.DescriptorSetLayout{p.setLayout},
		PPushConstantRanges: []vk.PushConstantRange{{StageFlags: spriteStages, Size: uint32(spriteStateSize)}},
	}, nil)
	if err != nil {
		p.close()
		return nil, fmt.Errorf("create sprite pipeline layout: %w", err)
	}
	return p, nil
}

func (p *spritePass) newPipeline(blend SpriteBlend) (vk.Pipeline, error) {
	var vertex SpriteVertex
	mask := vk.COLOR_COMPONENT_R_BIT | vk.COLOR_COMPONENT_G_BIT | vk.COLOR_COMPONENT_B_BIT
	if p.writeAlpha {
		mask |= vk.COLOR_COMPONENT_A_BIT
	}
	src, dst := vk.BLEND_FACTOR_SRC_ALPHA, vk.BLEND_FACTOR_ONE_MINUS_SRC_ALPHA
	switch blend {
	case SpriteAdd:
		src, dst = vk.BLEND_FACTOR_ONE, vk.BLEND_FACTOR_ONE
	case SpriteAddAlpha:
		dst = vk.BLEND_FACTOR_ONE
	}
	return p.device.newGraphicsPipeline(graphicsPipeline{
		vertex: shaders.SpriteVertexSPIRV, fragment: shaders.SpriteFragmentSPIRV,
		input: vk.PipelineVertexInputStateCreateInfo{
			PVertexBindingDescriptions: []vk.VertexInputBindingDescription{{Stride: uint32(spriteStride)}},
			PVertexAttributeDescriptions: []vk.VertexInputAttributeDescription{
				{Location: 0, Format: vk.FORMAT_R32G32_SFLOAT, Offset: uint32(unsafe.Offsetof(vertex.Position))},
				{Location: 1, Format: vk.FORMAT_R32G32_SFLOAT, Offset: uint32(unsafe.Offsetof(vertex.UV))},
				{Location: 2, Format: vk.FORMAT_R32G32B32A32_SFLOAT, Offset: uint32(unsafe.Offsetof(vertex.Color))},
				{Location: 3, Format: vk.FORMAT_R32G32_SFLOAT, Offset: uint32(unsafe.Offsetof(vertex.Label))},
				{Location: 4, Format: vk.FORMAT_R32_UINT, Offset: uint32(unsafe.Offsetof(vertex.TextureSlot))},
			},
		},
		assembly: vk.PipelineInputAssemblyStateCreateInfo{Topology: vk.PRIMITIVE_TOPOLOGY_TRIANGLE_LIST},
		raster:   vk.PipelineRasterizationStateCreateInfo{LineWidth: 1},
		blend: []vk.PipelineColorBlendAttachmentState{{
			BlendEnable: true, SrcColorBlendFactor: src, DstColorBlendFactor: dst,
			SrcAlphaBlendFactor: src, DstAlphaBlendFactor: dst,
			ColorWriteMask: mask,
		}},
		colorFormats: []vk.Format{p.color}, depthFormat: p.depth, samples: vk.SAMPLE_COUNT_1_BIT,
		layout: p.layout,
	})
}

func (p *spritePass) close() {
	d := p.device
	p.stream.close(d)
	if p.pool != 0 {
		vk.DestroyDescriptorPool(d.logical, p.pool, nil)
	}
	for _, pipeline := range p.pipelines {
		if pipeline != 0 {
			vk.DestroyPipeline(d.logical, pipeline, nil)
		}
	}
	if p.layout != 0 {
		vk.DestroyPipelineLayout(d.logical, p.layout, nil)
	}
	if p.setLayout != 0 {
		vk.DestroyDescriptorSetLayout(d.logical, p.setLayout, nil)
	}
	*p = spritePass{device: d}
}

// prepare uploads a frame's batches after the previous frame completed. Keep
// their order, since overlapping quads depend on the earlier framebuffer color.
func (p *spritePass) prepare(batches []spriteBatch) error {
	p.sets = nil
	if len(batches) == 0 {
		return nil
	}
	if len(batches) > math.MaxUint32/spriteSampleCount {
		return fmt.Errorf("too many sprite batches")
	}
	vertices := 0
	for _, batch := range batches {
		if batch.blend >= spriteBlendCount {
			return fmt.Errorf("invalid sprite blend mode %d", batch.blend)
		}
		if p.pipelines[batch.blend] == 0 {
			pipeline, err := p.newPipeline(batch.blend)
			if err != nil {
				return err
			}
			p.pipelines[batch.blend] = pipeline
		}
		if len(batch.vertices) == 0 || len(batch.vertices) > min(math.MaxInt/spriteStride, math.MaxUint32)-vertices {
			return fmt.Errorf("invalid sprite batch size %d", len(batch.vertices))
		}
		vertices += len(batch.vertices)
	}
	if err := p.upload(batches, vertices*spriteStride); err != nil {
		return err
	}
	return p.bindSamples(batches)
}

func (p *spritePass) upload(batches []spriteBatch, size int) error {
	d := p.device
	if size > p.streamBytes {
		newSize := max(size, p.streamBytes*2)
		stream, err := d.newBuffer(vk.DeviceSize(newSize), vk.BUFFER_USAGE_VERTEX_BUFFER_BIT,
			vk.MEMORY_PROPERTY_HOST_VISIBLE_BIT|vk.MEMORY_PROPERTY_HOST_COHERENT_BIT)
		if err != nil {
			return err
		}
		p.stream.close(d)
		p.stream, p.streamBytes = stream, newSize
	}
	mapped, err := p.stream.memory.bytes()
	if err != nil {
		return fmt.Errorf("map Vulkan sprite stream: %w", err)
	}
	dst := mapped[:size]
	for _, batch := range batches {
		src := unsafe.Slice((*byte)(unsafe.Pointer(&batch.vertices[0])), len(batch.vertices)*spriteStride)
		dst = dst[copy(dst, src):]
	}
	return nil
}

func (p *spritePass) bindSamples(batches []spriteBatch) error {
	d := p.device
	const kind = vk.DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER
	clear(p.sampleSets)
	p.uniqueSamples = p.uniqueSamples[:0]
	p.batchSets = p.batchSets[:0]
	for _, batch := range batches {
		index, found := p.sampleSets[batch.samples]
		if !found {
			index = len(p.uniqueSamples)
			p.sampleSets[batch.samples] = index
			p.uniqueSamples = append(p.uniqueSamples, batch.samples)
		}
		p.batchSets = append(p.batchSets, index)
	}
	count := len(p.uniqueSamples)
	if count > p.setCapacity {
		capacity := max(count, 32, min(math.MaxUint32/spriteSampleCount, p.setCapacity*2))
		pool, err := vk.CreateDescriptorPool(d.logical, &vk.DescriptorPoolCreateInfo{
			MaxSets: uint32(capacity), PPoolSizes: []vk.DescriptorPoolSize{{Typ: kind, DescriptorCount: uint32(capacity * spriteSampleCount)}},
		}, nil)
		if err != nil {
			return fmt.Errorf("create Vulkan sprite descriptor pool: %w", err)
		}
		if p.pool != 0 {
			vk.DestroyDescriptorPool(d.logical, p.pool, nil)
		}
		p.pool, p.setCapacity = pool, capacity
	} else if err := vk.ResetDescriptorPool(d.logical, p.pool, 0); err != nil {
		return fmt.Errorf("reset Vulkan sprite descriptor pool: %w", err)
	}
	p.setLayouts = slices.Grow(p.setLayouts[:0], count)[:count]
	for i := range p.setLayouts {
		p.setLayouts[i] = p.setLayout
	}
	sets, err := vk.AllocateDescriptorSets(d.logical, &vk.DescriptorSetAllocateInfo{
		DescriptorPool: p.pool, PSetLayouts: p.setLayouts,
	})
	if err != nil {
		return fmt.Errorf("allocate Vulkan sprite descriptors: %w", err)
	}
	writes := slices.Grow(p.writes[:0], count*3)
	for i := range p.uniqueSamples {
		samples := p.uniqueSamples[i][:]
		writes = append(writes,
			vk.WriteDescriptorSet{DstSet: sets[i], DstBinding: 0, DescriptorType: kind, PImageInfo: samples[:spriteColorSlots]},
			vk.WriteDescriptorSet{DstSet: sets[i], DstBinding: 1, DescriptorType: kind, PImageInfo: samples[spriteColorSlots : spriteColorSlots+1]},
			vk.WriteDescriptorSet{DstSet: sets[i], DstBinding: 2, DescriptorType: kind, PImageInfo: samples[spriteColorSlots+1:]},
		)
	}
	vk.UpdateDescriptorSets(d.logical, writes, nil)
	clear(writes)
	p.writes = writes[:0]
	p.sets = sets
	return nil
}

func (p *spritePass) draw(cmd vk.CommandBuffer, batches []spriteBatch, firstDescriptor int) {
	if len(batches) == 0 {
		return
	}
	vk.CmdBindVertexBuffers(cmd, 0, []vk.Buffer{p.stream.buffer}, []vk.DeviceSize{0})
	var bound vk.Pipeline
	boundSet := -1
	for i := range batches {
		batch := &batches[i]
		if pipeline := p.pipelines[batch.blend]; bound != pipeline {
			vk.CmdBindPipeline(cmd, vk.PIPELINE_BIND_POINT_GRAPHICS, pipeline)
			bound = pipeline
		}
		params := unsafe.Slice((*byte)(unsafe.Pointer(&batch.state)), spriteStateSize)
		vk.CmdPushConstants(cmd, p.layout, spriteStages, 0, params)
		index := p.batchSets[firstDescriptor+i]
		if boundSet != index {
			vk.CmdBindDescriptorSets(cmd, vk.PIPELINE_BIND_POINT_GRAPHICS, p.layout, 0, p.sets[index:index+1], nil)
			boundSet = index
		}
		vk.CmdDraw(cmd, uint32(len(batch.vertices)), 1, batch.first, 0)
	}
}
