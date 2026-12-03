package vulkan

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/shaders"
	vk "github.com/bbredesen/go-vk"
)

const sceneUniformBinding = 8
const skinPaletteBinding = 9
const clothPositionsBinding = 10
const maxSkinBones = 256
const paletteBytes = 64 * maxSkinBones
const terrainBitsBinding = 15
const sceneTextureCount = 8
const indexedIndirectStride = int(unsafe.Sizeof(vk.DrawIndexedIndirectCommand{}))
const meshInstanceStride = int(unsafe.Sizeof(MeshInstance{}))

// SceneUniforms matches scene_uniforms.glsl's std140 layout.
type SceneUniforms struct {
	Model, ModelViewProjection, ModelView [16]float32
	ClipPlane, LightAmbient, Fog          [4]float32
	FogTileAlpha, Tint, UVTimeFade        [4]float32
	MaterialFlags                         [4]uint32
	WaterFlags                            [4]int32
	ReflectionViewport                    [4]float32
	Projector                             [16]float32
}

type MeshBlend uint8

const (
	MeshOpaque MeshBlend = iota
	MeshAlpha
	MeshAdditive
	MeshMultiply
	MeshCustomBlend
)

// MeshRaster describes the depth, face and blend state at submission.
type MeshRaster struct {
	Lines, ClothInstanced            bool
	MapMaterial                      bool
	InstanceColor, EffectKeyframes   bool
	EffectPackedKeys, EquipmentBatch bool
	DepthEqual                       bool
	DepthBias                        float32
	Source, Destination              vk.BlendFactor
	Blend                            MeshBlend
	DepthTest, DepthWrite, ReverseZ  bool
	CullBack, Clockwise              bool
}

// MeshMaterial binds the scene shader's sampled data. The final slot is an
// unsigned terrain-layer mask, while the preceding slots are color images.
type MeshMaterial struct {
	Textures   [sceneTextureCount]*SpriteTexture
	Repeat     [sceneTextureCount]bool
	NearestMip [sceneTextureCount]bool
}

type sceneDraw struct {
	indirectFirst, indirectCount     int
	instanceFirst                    int
	instanceCount                    uint32
	mapTextureFirst, mapTextureCount int
	samples                          vk.SampleCountFlagBits
	first, count                     uint32
	baseVertex                       int32
	mesh                             *Mesh
	uniforms                         SceneUniforms
	material                         MeshMaterial
	raster                           MeshRaster
	terrainOverlay                   bool
	palette                          int
}

type scenePipelineKey struct {
	samples        vk.SampleCountFlagBits
	raster         MeshRaster
	skinned        bool
	instanced      bool
	mapBatch       bool
	terrainOverlay bool
}

func (d sceneDraw) pipelineKey() scenePipelineKey {
	batch := d.mapTextureCount != 0 && !d.terrainOverlay
	return scenePipelineKey{
		samples: d.samples, raster: d.raster, skinned: d.skinned(),
		instanced: d.instanceCount != 0 || batch, mapBatch: batch, terrainOverlay: d.terrainOverlay,
	}
}

func (d sceneDraw) skinned() bool { return d.mesh != nil && d.mesh.skinned }

type sceneDescriptorMaterial struct {
	material MeshMaterial
	valid    bool
}

type scenePass struct {
	writeAlpha                          bool
	device                              *Device
	target                              *offscreen
	layout                              vk.PipelineLayout
	setLayout                           vk.DescriptorSetLayout
	samplers                            [4]vk.Sampler
	nearest                             vk.Sampler
	emptyTerrain                        attachment
	pool                                vk.DescriptorPool
	poolCapacity                        int
	sets                                []vk.DescriptorSet
	setLayouts                          []vk.DescriptorSetLayout
	materials                           []MeshMaterial
	materialSets                        map[MeshMaterial]int
	drawSets                            []int
	imageInfos                          []vk.DescriptorImageInfo
	descriptorWrites                    []vk.WriteDescriptorSet
	boundMaterials                      []sceneDescriptorMaterial
	descriptorUniforms, descriptorCloth vk.Buffer
	descriptorFallback                  *SpriteTexture
	uniforms                            allocation
	indirect                            allocation
	indirectBytes                       int
	instances                           allocation
	clothPositions                      allocation
	clothBytes                          int
	instanceBytes                       int
	streamVertices, streamIndices       allocation
	vertexBytes, indexBytes             int
	uniformBytes, stride, paletteStride int
	paletteStart                        int
	pipelines                           map[scenePipelineKey]vk.Pipeline
	mapDescriptors                      mapDescriptors
	crowd                               skinCrowdPass
	effectLayout, packedEffectLayout    vk.PipelineLayout
}

func (d *Device) newScenePass(t *offscreen, writeAlpha bool) (*scenePass, error) {
	p := &scenePass{
		device: d, target: t, writeAlpha: writeAlpha,
		pipelines: make(map[scenePipelineKey]vk.Pipeline), materialSets: make(map[MeshMaterial]int),
	}
	if err := p.init(); err != nil {
		p.close()
		return nil, fmt.Errorf("create Vulkan scene resources: %w", err)
	}
	return p, nil
}

func (p *scenePass) init() (err error) {
	d := p.device
	const vertexAndFragment = vk.SHADER_STAGE_VERTEX_BIT | vk.SHADER_STAGE_FRAGMENT_BIT
	bindings := make([]vk.DescriptorSetLayoutBinding, sceneTextureCount+3)
	for i := range sceneTextureCount {
		bindings[i] = vk.DescriptorSetLayoutBinding{
			Binding: sceneTextureBinding(i), DescriptorType: vk.DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER,
			DescriptorCount: 1, StageFlags: vk.SHADER_STAGE_FRAGMENT_BIT,
		}
	}
	bindings[sceneTextureCount] = vk.DescriptorSetLayoutBinding{
		Binding: sceneUniformBinding, DescriptorType: vk.DESCRIPTOR_TYPE_UNIFORM_BUFFER_DYNAMIC,
		DescriptorCount: 1, StageFlags: vertexAndFragment,
	}
	bindings[sceneTextureCount+1] = vk.DescriptorSetLayoutBinding{
		Binding: skinPaletteBinding, DescriptorType: vk.DESCRIPTOR_TYPE_UNIFORM_BUFFER_DYNAMIC,
		DescriptorCount: 1, StageFlags: vk.SHADER_STAGE_VERTEX_BIT,
	}
	bindings[sceneTextureCount+2] = vk.DescriptorSetLayoutBinding{
		Binding: clothPositionsBinding, DescriptorType: vk.DESCRIPTOR_TYPE_STORAGE_BUFFER,
		DescriptorCount: 1, StageFlags: vk.SHADER_STAGE_VERTEX_BIT,
	}
	p.setLayout, err = vk.CreateDescriptorSetLayout(d.logical, &vk.DescriptorSetLayoutCreateInfo{PBindings: bindings}, nil)
	if err != nil {
		return err
	}
	p.layout, err = vk.CreatePipelineLayout(d.logical, &vk.PipelineLayoutCreateInfo{PSetLayouts: []vk.DescriptorSetLayout{p.setLayout}}, nil)
	if err != nil {
		return err
	}
	for i := range p.samplers {
		mode, mip := vk.SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE, vk.SAMPLER_MIPMAP_MODE_LINEAR
		if i&1 != 0 {
			mode = vk.SAMPLER_ADDRESS_MODE_REPEAT
		}
		if i&2 != 0 {
			mip = vk.SAMPLER_MIPMAP_MODE_NEAREST
		}
		p.samplers[i], err = vk.CreateSampler(d.logical, &vk.SamplerCreateInfo{
			MagFilter: vk.FILTER_LINEAR, MinFilter: vk.FILTER_LINEAR, MaxLod: vk.LOD_CLAMP_NONE,
			MipmapMode:   mip,
			AddressModeU: mode, AddressModeV: mode, AddressModeW: mode,
		}, nil)
		if err != nil {
			return err
		}
	}
	p.nearest, err = vk.CreateSampler(d.logical, &vk.SamplerCreateInfo{
		AddressModeU: vk.SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE,
		AddressModeV: vk.SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE,
		AddressModeW: vk.SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE,
	}, nil)
	if err != nil {
		return err
	}
	p.emptyTerrain, err = d.uploadImage(1, 1, vk.FORMAT_R8_UINT, 0, [][]byte{{0}})
	if err != nil {
		return err
	}
	alignment := int(vk.GetPhysicalDeviceProperties(d.physical).Limits.MinUniformBufferOffsetAlignment)
	const uniformSize = int(unsafe.Sizeof(SceneUniforms{}))
	p.stride = (uniformSize + alignment - 1) &^ (alignment - 1)
	p.paletteStride = (paletteBytes + alignment - 1) &^ (alignment - 1)
	return nil
}

func sceneTextureBinding(slot int) uint32 {
	if slot == sceneTextureCount-1 {
		return terrainBitsBinding
	}
	return uint32(slot)
}

func (p *scenePass) close() {
	d := p.device
	p.uniforms.close(d)
	p.indirect.close(d)
	p.instances.close(d)
	p.clothPositions.close(d)
	p.streamVertices.close(d)
	p.streamIndices.close(d)
	if p.pool != 0 {
		vk.DestroyDescriptorPool(d.logical, p.pool, nil)
	}
	for _, pipeline := range p.pipelines {
		vk.DestroyPipeline(d.logical, pipeline, nil)
	}
	p.crowd.close(d)
	if p.effectLayout != 0 {
		vk.DestroyPipelineLayout(d.logical, p.effectLayout, nil)
	}
	if p.packedEffectLayout != 0 {
		vk.DestroyPipelineLayout(d.logical, p.packedEffectLayout, nil)
	}
	p.mapDescriptors.close(d)
	if p.layout != 0 {
		vk.DestroyPipelineLayout(d.logical, p.layout, nil)
	}
	if p.setLayout != 0 {
		vk.DestroyDescriptorSetLayout(d.logical, p.setLayout, nil)
	}
	for _, sampler := range p.samplers {
		if sampler != 0 {
			vk.DestroySampler(d.logical, sampler, nil)
		}
	}
	if p.nearest != 0 {
		vk.DestroySampler(d.logical, p.nearest, nil)
	}
	p.emptyTerrain.close(d)
}

func (p *scenePass) prepare(frame *Frame) error {
	draws, indirect, instances := frame.meshes, frame.indirect, frame.instances
	if len(draws) == 0 {
		return nil
	}
	if len(draws) > min(math.MaxUint32/sceneTextureCount, math.MaxInt/p.stride) {
		return errors.New("too many Vulkan mesh draws")
	}
	if len(frame.mapTextures) > 0 {
		if err := p.prepareMapDescriptors(frame); err != nil {
			return err
		}
	}
	if len(frame.skinInstances) != 0 {
		if err := p.prepareSkinCrowd(frame); err != nil {
			return err
		}
	}
	for _, draw := range draws {
		key := draw.pipelineKey()
		if p.pipelines[key] != 0 {
			continue
		}
		pipeline, err := p.newPipeline(key)
		if err != nil {
			return err
		}
		p.pipelines[key] = pipeline
	}
	if err := p.uploadUniforms(frame); err != nil {
		return err
	}
	if len(indirect) > 0 {
		data := unsafe.Slice((*byte)(unsafe.Pointer(&indirect[0])), len(indirect)*indexedIndirectStride)
		if err := p.uploadGeometry(&p.indirect, &p.indirectBytes, vk.BUFFER_USAGE_INDIRECT_BUFFER_BIT, data); err != nil {
			return err
		}
	}
	if len(instances) > 0 {
		data := unsafe.Slice((*byte)(unsafe.Pointer(&instances[0])), len(instances)*meshInstanceStride)
		if err := p.uploadGeometry(&p.instances, &p.instanceBytes, vk.BUFFER_USAGE_VERTEX_BUFFER_BIT, data); err != nil {
			return err
		}
	}
	if len(frame.clothPositions) > 0 {
		data := unsafe.Slice((*byte)(unsafe.Pointer(&frame.clothPositions[0])), len(frame.clothPositions)*16)
		if err := p.uploadGeometry(&p.clothPositions, &p.clothBytes, vk.BUFFER_USAGE_STORAGE_BUFFER_BIT, data); err != nil {
			return err
		}
	}
	if len(frame.meshIndices) > 0 {
		if err := p.uploadGeometry(&p.streamVertices, &p.vertexBytes, vk.BUFFER_USAGE_VERTEX_BUFFER_BIT, frame.meshVertices); err != nil {
			return err
		}
		indices := unsafe.Slice((*byte)(unsafe.Pointer(&frame.meshIndices[0])), len(frame.meshIndices)*4)
		if err := p.uploadGeometry(&p.streamIndices, &p.indexBytes, vk.BUFFER_USAGE_INDEX_BUFFER_BIT, indices); err != nil {
			return err
		}
	}
	p.collectMaterials(draws)
	if err := p.allocateDescriptors(len(p.materials)); err != nil {
		return err
	}
	p.writeDescriptors(frame.fallback)
	return nil
}

func (p *scenePass) uploadGeometry(dst *allocation, capacity *int, usage vk.BufferUsageFlags, data []byte) error {
	d := p.device
	size := len(data)
	if size > *capacity {
		next := max(size, min(*capacity, math.MaxInt/2)*2)
		buffer, err := d.newBuffer(vk.DeviceSize(next), usage,
			vk.MEMORY_PROPERTY_HOST_VISIBLE_BIT|vk.MEMORY_PROPERTY_HOST_COHERENT_BIT)
		if err != nil {
			return err
		}
		dst.close(d)
		*dst, *capacity = buffer, next
	}
	mapped, err := dst.memory.bytes()
	if err != nil {
		return fmt.Errorf("map Vulkan geometry data: %w", err)
	}
	copy(mapped, data)
	return nil
}

func (p *scenePass) newPipeline(key scenePipelineKey) (vk.Pipeline, error) {
	state := key.raster
	depth := vk.COMPARE_OP_LESS_OR_EQUAL
	if state.ReverseZ {
		depth = vk.COMPARE_OP_GREATER_OR_EQUAL
	}
	if state.DepthEqual {
		depth = vk.COMPARE_OP_EQUAL
	}
	raster := vk.PipelineRasterizationStateCreateInfo{
		LineWidth: 1, FrontFace: vk.FRONT_FACE_CLOCKWISE,
		DepthBiasEnable:         state.DepthBias != 0,
		DepthBiasConstantFactor: state.DepthBias, DepthBiasSlopeFactor: state.DepthBias,
	}
	// Native passes use a GL-oriented viewport. Increasing Vulkan framebuffer
	// Y goes down in storage, so front-face selection is inverted.
	if state.Clockwise {
		raster.FrontFace = vk.FRONT_FACE_COUNTER_CLOCKWISE
	}
	if state.CullBack {
		raster.CullMode = vk.CULL_MODE_BACK_BIT
	}
	vertex, fragment := shaders.SceneVertexSPIRV, shaders.SceneFragmentSPIRV
	stride, lastFormat := uint32(meshStride), vk.FORMAT_R32G32_SFLOAT
	if key.skinned {
		vertex, stride, lastFormat = shaders.SkinVertexSPIRV, skinStride, vk.FORMAT_R32G32B32_SFLOAT
	}
	if !p.device.clip {
		vertex, fragment = shaders.SceneClipVertexSPIRV, shaders.SceneClipFragmentSPIRV
		if key.skinned {
			vertex = shaders.SkinClipVertexSPIRV
		}
	}
	if state.MapMaterial {
		vertex, fragment = shaders.MapVertexSPIRV, shaders.MapFragmentSPIRV
		if !p.device.clip {
			vertex, fragment = shaders.MapClipVertexSPIRV, shaders.MapClipFragmentSPIRV
		}
	}
	input := vk.PipelineVertexInputStateCreateInfo{
		PVertexBindingDescriptions: []vk.VertexInputBindingDescription{{Stride: stride}},
		PVertexAttributeDescriptions: []vk.VertexInputAttributeDescription{
			{Location: 0, Format: vk.FORMAT_R32G32B32_SFLOAT},
			{Location: 1, Format: vk.FORMAT_R32G32B32_SFLOAT, Offset: 12},
			{Location: 2, Format: vk.FORMAT_R32G32_SFLOAT, Offset: 24},
			{Location: 3, Format: lastFormat, Offset: 32},
		},
	}
	if key.skinned {
		input.PVertexAttributeDescriptions = append(input.PVertexAttributeDescriptions, vk.VertexInputAttributeDescription{Location: 4, Format: vk.FORMAT_R8G8B8A8_UINT, Offset: 44})
	}
	if key.instanced && !key.skinned {
		vertex = shaders.SceneInstancedVertexSPIRV
		if !p.device.clip {
			vertex = shaders.SceneInstancedClipVertexSPIRV
		}
		if state.MapMaterial {
			vertex = shaders.MapInstancedVertexSPIRV
			if !p.device.clip {
				vertex = shaders.MapInstancedClipVertexSPIRV
			}
		}
		input.PVertexBindingDescriptions = append(input.PVertexBindingDescriptions, vk.VertexInputBindingDescription{
			Binding: 1, Stride: uint32(meshInstanceStride), InputRate: vk.VERTEX_INPUT_RATE_INSTANCE,
		})
		for column := range uint32(12) {
			input.PVertexAttributeDescriptions = append(input.PVertexAttributeDescriptions, vk.VertexInputAttributeDescription{
				Location: 4 + column, Binding: 1, Format: vk.FORMAT_R32G32B32A32_SFLOAT, Offset: 16 * column,
			})
		}
	}
	if state.ClothInstanced {
		vertex = shaders.ClothInstancedVertexSPIRV
		if !p.device.clip {
			vertex = shaders.ClothInstancedClipVertexSPIRV
		}
		input.PVertexAttributeDescriptions[0] = vk.VertexInputAttributeDescription{
			Location: 0, Binding: 1, Format: vk.FORMAT_R32_UINT, Offset: uint32(unsafe.Offsetof(MeshInstance{}.ClothOffset)),
		}
	}
	if key.instanced && state.InstanceColor {
		vertex, fragment = shaders.SceneColoredVertexSPIRV, shaders.SceneColoredFragmentSPIRV
		if !p.device.clip {
			vertex, fragment = shaders.SceneColoredClipVertexSPIRV, shaders.SceneColoredClipFragmentSPIRV
		}
		input.PVertexAttributeDescriptions = append(input.PVertexAttributeDescriptions, vk.VertexInputAttributeDescription{
			Location: 16, Binding: 1, Format: vk.FORMAT_R32G32B32A32_SFLOAT, Offset: uint32(unsafe.Offsetof(MeshInstance{}.Color)),
		})
	}
	layout := p.layout
	if state.EffectKeyframes {
		if p.effectLayout == 0 {
			var err error
			p.effectLayout, err = vk.CreatePipelineLayout(p.device.logical, &vk.PipelineLayoutCreateInfo{
				PSetLayouts: []vk.DescriptorSetLayout{p.setLayout, p.device.effectKeyLayout},
			}, nil)
			if err != nil {
				return 0, err
			}
		}
		layout = p.effectLayout
		vertex = shaders.EffectKeysVertexSPIRV
		if !p.device.clip {
			vertex = shaders.EffectKeysClipVertexSPIRV
		}
		input.PVertexAttributeDescriptions = append(input.PVertexAttributeDescriptions, vk.VertexInputAttributeDescription{
			Location: 17, Binding: 1, Format: vk.FORMAT_R32G32B32A32_SFLOAT, Offset: uint32(unsafe.Offsetof(MeshInstance{}.EffectPose)),
		})
	}
	if key.instanced && key.skinned {
		layout, vertex = p.crowd.layout, shaders.SkinCrowdVertexSPIRV
		if !p.device.clip {
			vertex = shaders.SkinCrowdClipVertexSPIRV
		}
	}
	if key.terrainOverlay {
		layout = p.mapDescriptors.pipelineLayout
		vertex, fragment = shaders.TerrainOverlayVertexSPIRV, shaders.TerrainOverlayFragmentSPIRV
		if !p.device.clip {
			vertex, fragment = shaders.TerrainOverlayClipVertexSPIRV, shaders.TerrainOverlayClipFragmentSPIRV
		}
	}
	if key.mapBatch && key.skinned {
		layout = p.crowd.batchLayout
		vertex, fragment = shaders.SkinBatchVertexSPIRV, shaders.SkinBatchFragmentSPIRV
		if !p.device.clip {
			vertex, fragment = shaders.SkinBatchClipVertexSPIRV, shaders.SkinBatchClipFragmentSPIRV
		}
	}
	if key.mapBatch && state.ClothInstanced {
		layout = p.mapDescriptors.pipelineLayout
		vertex, fragment = shaders.ClothBatchVertexSPIRV, shaders.ClothBatchFragmentSPIRV
		if !p.device.clip {
			vertex, fragment = shaders.ClothBatchClipVertexSPIRV, shaders.ClothBatchClipFragmentSPIRV
		}
		input.PVertexAttributeDescriptions[1] = vk.VertexInputAttributeDescription{
			Location: 1, Binding: 1, Format: vk.FORMAT_R32_UINT, Offset: uint32(unsafe.Offsetof(MeshInstance{}.TextureIndex)),
		}
	} else if key.mapBatch && !key.skinned {
		slot := uint32(16)
		if state.InstanceColor {
			slot = 17
			vertex, fragment = shaders.EffectBatchVertexSPIRV, shaders.EffectBatchFragmentSPIRV
			if !p.device.clip {
				vertex, fragment = shaders.EffectBatchClipVertexSPIRV, shaders.EffectBatchClipFragmentSPIRV
			}
		} else if state.EquipmentBatch {
			vertex, fragment = shaders.EquipmentBatchVertexSPIRV, shaders.EquipmentBatchFragmentSPIRV
			if !p.device.clip {
				vertex, fragment = shaders.EquipmentBatchClipVertexSPIRV, shaders.EquipmentBatchClipFragmentSPIRV
			}
		} else {
			vertex, fragment = shaders.MapBatchVertexSPIRV, shaders.MapBatchFragmentSPIRV
			input.PVertexAttributeDescriptions[3] = vk.VertexInputAttributeDescription{
				Location: 3, Binding: 1, Format: vk.FORMAT_R32_SFLOAT, Offset: uint32(unsafe.Offsetof(MeshInstance{}.EffectPose)),
			}
			if !p.device.clip {
				vertex, fragment = shaders.MapBatchClipVertexSPIRV, shaders.MapBatchClipFragmentSPIRV
			}
		}
		input.PVertexAttributeDescriptions = append(input.PVertexAttributeDescriptions, vk.VertexInputAttributeDescription{
			Location: slot, Binding: 1, Format: vk.FORMAT_R32_UINT, Offset: uint32(unsafe.Offsetof(MeshInstance{}.TextureIndex)),
		})
		layout = p.mapDescriptors.pipelineLayout
		if state.EffectPackedKeys {
			if p.packedEffectLayout == 0 {
				var err error
				p.packedEffectLayout, err = vk.CreatePipelineLayout(p.device.logical, &vk.PipelineLayoutCreateInfo{
					PSetLayouts: []vk.DescriptorSetLayout{p.setLayout, p.mapDescriptors.layout, p.device.effectKeyLayout},
				}, nil)
				if err != nil {
					return 0, err
				}
			}
			layout, vertex = p.packedEffectLayout, shaders.EffectPackedKeysVertexSPIRV
			if !p.device.clip {
				vertex = shaders.EffectPackedKeysClipVertexSPIRV
			}
			input.PVertexAttributeDescriptions[1] = vk.VertexInputAttributeDescription{
				Location: 1, Binding: 1, Format: vk.FORMAT_R32G32B32A32_SFLOAT, Offset: uint32(unsafe.Offsetof(MeshInstance{}.EffectPose)),
			}
		}
	}
	topology := vk.PRIMITIVE_TOPOLOGY_TRIANGLE_LIST
	if state.Lines {
		topology = vk.PRIMITIVE_TOPOLOGY_LINE_LIST
	}
	return p.device.newGraphicsPipeline(graphicsPipeline{
		vertex: vertex, fragment: fragment,
		input:    input,
		assembly: vk.PipelineInputAssemblyStateCreateInfo{Topology: topology},
		raster:   raster,
		depth: vk.PipelineDepthStencilStateCreateInfo{
			DepthTestEnable: state.DepthTest, DepthWriteEnable: state.DepthWrite, DepthCompareOp: depth,
		},
		blend:        []vk.PipelineColorBlendAttachmentState{sceneBlend(state, p.writeAlpha)},
		colorFormats: []vk.Format{colorFormat}, depthFormat: p.target.depthFormat,
		samples: key.samples, layout: layout,
	})
}

func sceneBlend(raster MeshRaster, writeAlpha bool) vk.PipelineColorBlendAttachmentState {
	state := vk.PipelineColorBlendAttachmentState{
		ColorWriteMask: vk.COLOR_COMPONENT_R_BIT | vk.COLOR_COMPONENT_G_BIT | vk.COLOR_COMPONENT_B_BIT,
		BlendEnable:    raster.Blend != MeshOpaque,
	}
	switch raster.Blend {
	case MeshAlpha:
		state.SrcColorBlendFactor, state.DstColorBlendFactor = vk.BLEND_FACTOR_SRC_ALPHA, vk.BLEND_FACTOR_ONE_MINUS_SRC_ALPHA
	case MeshAdditive:
		state.SrcColorBlendFactor, state.DstColorBlendFactor = vk.BLEND_FACTOR_SRC_ALPHA, vk.BLEND_FACTOR_ONE
	case MeshMultiply:
		state.SrcColorBlendFactor, state.DstColorBlendFactor = vk.BLEND_FACTOR_DST_COLOR, vk.BLEND_FACTOR_ZERO
	case MeshCustomBlend:
		state.SrcColorBlendFactor, state.DstColorBlendFactor = raster.Source, raster.Destination
	}
	if writeAlpha {
		state.ColorWriteMask |= vk.COLOR_COMPONENT_A_BIT
		state.SrcAlphaBlendFactor, state.DstAlphaBlendFactor = state.SrcColorBlendFactor, state.DstColorBlendFactor
	}
	return state
}

func (p *scenePass) uploadUniforms(f *Frame) error {
	d := p.device
	p.paletteStart = len(f.meshes) * p.stride
	if len(f.palettes) > (math.MaxInt-p.paletteStart)/p.paletteStride {
		return errors.New("Vulkan actor palettes exceed available address space")
	}
	// Even without an actor pose, the layout binds a valid palette at offset zero.
	size := max(p.paletteStart+len(f.palettes)*p.paletteStride, paletteBytes)
	if uint64(size) > math.MaxUint32 {
		return errors.New("Vulkan scene uniforms exceed the dynamic offset range")
	}
	if size > p.uniformBytes {
		capacity := max(size, p.uniformBytes*2)
		buffer, err := d.newBuffer(vk.DeviceSize(capacity), vk.BUFFER_USAGE_UNIFORM_BUFFER_BIT,
			vk.MEMORY_PROPERTY_HOST_VISIBLE_BIT|vk.MEMORY_PROPERTY_HOST_COHERENT_BIT)
		if err != nil {
			return err
		}
		p.uniforms.close(d)
		p.uniforms, p.uniformBytes = buffer, capacity
	}
	mapped, err := p.uniforms.memory.bytes()
	if err != nil {
		return fmt.Errorf("map Vulkan scene uniforms: %w", err)
	}
	dst := mapped[:size]
	const uniformSize = int(unsafe.Sizeof(SceneUniforms{}))
	for i := range f.meshes {
		src := unsafe.Slice((*byte)(unsafe.Pointer(&f.meshes[i].uniforms)), uniformSize)
		copy(dst[i*p.stride:], src)
	}
	for i, pose := range f.palettes {
		matrices := unsafe.Slice((*byte)(unsafe.Pointer(&f.paletteMatrices[pose.first])), pose.count*64)
		copy(dst[p.paletteStart+i*p.paletteStride:], matrices)
	}
	return nil
}

func (p *scenePass) collectMaterials(draws []sceneDraw) {
	clear(p.materialSets)
	clear(p.materials)
	p.materials = p.materials[:0]
	p.drawSets = p.drawSets[:0]
	for i := range draws {
		material := draws[i].material
		index, found := p.materialSets[material]
		if !found {
			index = len(p.materials)
			p.materialSets[material] = index
			p.materials = append(p.materials, material)
		}
		p.drawSets = append(p.drawSets, index)
	}
}

func (p *scenePass) allocateDescriptors(count int) error {
	d := p.device
	if count > p.poolCapacity {
		capacity := max(count, 32, min(math.MaxUint32/sceneTextureCount, p.poolCapacity*2))
		pool, err := vk.CreateDescriptorPool(d.logical, &vk.DescriptorPoolCreateInfo{
			MaxSets: uint32(capacity),
			PPoolSizes: []vk.DescriptorPoolSize{
				{Typ: vk.DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER, DescriptorCount: uint32(capacity * sceneTextureCount)},
				{Typ: vk.DESCRIPTOR_TYPE_UNIFORM_BUFFER_DYNAMIC, DescriptorCount: uint32(capacity * 2)},
				{Typ: vk.DESCRIPTOR_TYPE_STORAGE_BUFFER, DescriptorCount: uint32(capacity)},
			},
		}, nil)
		if err != nil {
			return fmt.Errorf("create Vulkan scene descriptor pool: %w", err)
		}
		if p.pool != 0 {
			vk.DestroyDescriptorPool(d.logical, p.pool, nil)
		}
		p.pool, p.poolCapacity = pool, capacity
		p.sets = p.sets[:0]
		clear(p.boundMaterials)
		p.boundMaterials = p.boundMaterials[:0]
	}
	additional := count - len(p.sets)
	if additional <= 0 {
		return nil
	}
	p.setLayouts = slices.Grow(p.setLayouts[:0], additional)[:additional]
	for i := range p.setLayouts {
		p.setLayouts[i] = p.setLayout
	}
	sets, err := vk.AllocateDescriptorSets(d.logical, &vk.DescriptorSetAllocateInfo{DescriptorPool: p.pool, PSetLayouts: p.setLayouts})
	if err != nil {
		return fmt.Errorf("allocate Vulkan scene descriptors: %w", err)
	}
	p.sets = append(p.sets, sets...)
	p.boundMaterials = append(p.boundMaterials, make([]sceneDescriptorMaterial, additional)...)
	return nil
}

func (p *scenePass) writeDescriptors(fallback *SpriteTexture) {
	// A scene pass belongs to one frame slot. Its GPU work has retired
	// before prepare, so unchanged descriptor sets can be reused.
	if p.descriptorUniforms != p.uniforms.buffer || p.descriptorCloth != p.clothPositions.buffer ||
		p.descriptorFallback != fallback {
		clear(p.boundMaterials)
		p.descriptorUniforms = p.uniforms.buffer
		p.descriptorCloth = p.clothPositions.buffer
		p.descriptorFallback = fallback
	}
	clear(p.boundMaterials[len(p.materials):])
	imageCount := len(p.materials) * sceneTextureCount
	if cap(p.imageInfos) < imageCount {
		p.imageInfos = make([]vk.DescriptorImageInfo, imageCount)
	}
	images := p.imageInfos[:imageCount]
	writes := p.descriptorWrites[:0]
	uniform := []vk.DescriptorBufferInfo{{Buffer: p.uniforms.buffer, Rang: vk.DeviceSize(unsafe.Sizeof(SceneUniforms{}))}}
	palette := []vk.DescriptorBufferInfo{{Buffer: p.uniforms.buffer, Rang: paletteBytes}}
	cloth := []vk.DescriptorBufferInfo{{Buffer: p.clothPositions.buffer, Rang: vk.DeviceSize(p.clothBytes)}}
	for i, material := range p.materials {
		bound := &p.boundMaterials[i]
		if bound.valid && bound.material == material {
			continue
		}
		*bound = sceneDescriptorMaterial{material: material, valid: true}
		if p.clothPositions.buffer != 0 {
			writes = append(writes, vk.WriteDescriptorSet{
				DstSet: p.sets[i], DstBinding: clothPositionsBinding, DescriptorType: vk.DESCRIPTOR_TYPE_STORAGE_BUFFER,
				PBufferInfo: cloth,
			})
		}
		writes = append(writes, vk.WriteDescriptorSet{
			DstSet: p.sets[i], DstBinding: sceneUniformBinding, DescriptorType: vk.DESCRIPTOR_TYPE_UNIFORM_BUFFER_DYNAMIC,
			PBufferInfo: uniform,
		}, vk.WriteDescriptorSet{
			DstSet: p.sets[i], DstBinding: skinPaletteBinding, DescriptorType: vk.DESCRIPTOR_TYPE_UNIFORM_BUFFER_DYNAMIC,
			PBufferInfo: palette,
		})
		for slot, texture := range material.Textures {
			view := fallback.image.view
			index := 0
			if material.Repeat[slot] {
				index |= 1
			}
			if material.NearestMip[slot] {
				index |= 2
			}
			sampler := p.samplers[index]
			if slot == sceneTextureCount-1 {
				sampler, view = p.nearest, p.emptyTerrain.view
			}
			if texture != nil {
				view = texture.image.view
			}
			index = i*sceneTextureCount + slot
			images[index] = vk.DescriptorImageInfo{
				Sampler: sampler, ImageView: view, ImageLayout: vk.IMAGE_LAYOUT_SHADER_READ_ONLY_OPTIMAL,
			}
			writes = append(writes, vk.WriteDescriptorSet{
				DstSet: p.sets[i], DstBinding: sceneTextureBinding(slot), DescriptorType: vk.DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER,
				PImageInfo: images[index : index+1],
			})
		}
	}
	if len(writes) != 0 {
		vk.UpdateDescriptorSets(p.device.logical, writes, nil)
	}
	clear(writes)
	p.descriptorWrites = writes[:0]
}

func (p *scenePass) draw(cmd vk.CommandBuffer, draws []sceneDraw, firstDescriptor int) {
	var bound vk.Pipeline
	var boundMesh *Mesh
	geometryBound, instancesBound := false, false
	for i, draw := range draws {
		pipeline := p.pipelines[draw.pipelineKey()]
		if pipeline != bound {
			vk.CmdBindPipeline(cmd, vk.PIPELINE_BIND_POINT_GRAPHICS, pipeline)
			bound = pipeline
		}
		index := firstDescriptor + i
		set := p.drawSets[index]
		offsets := [2]uint32{uint32(index * p.stride), 0}
		if draw.palette != 0 {
			offsets[1] = uint32(p.paletteStart + (draw.palette-1)*p.paletteStride)
		}
		if draw.mapTextureCount != 0 && draw.skinned() {
			sets := [3]vk.DescriptorSet{p.sets[set], p.crowd.set, p.mapDescriptors.setsByDraw[index]}
			vk.CmdBindDescriptorSets(cmd, vk.PIPELINE_BIND_POINT_GRAPHICS, p.crowd.batchLayout, 0, sets[:], offsets[:])
		} else if draw.mapTextureCount != 0 {
			if draw.raster.EffectPackedKeys {
				sets := [3]vk.DescriptorSet{p.sets[set], p.mapDescriptors.setsByDraw[index], draw.mesh.effectSet}
				vk.CmdBindDescriptorSets(cmd, vk.PIPELINE_BIND_POINT_GRAPHICS, p.packedEffectLayout, 0, sets[:], offsets[:])
			} else {
				sets := [2]vk.DescriptorSet{p.sets[set], p.mapDescriptors.setsByDraw[index]}
				vk.CmdBindDescriptorSets(cmd, vk.PIPELINE_BIND_POINT_GRAPHICS, p.mapDescriptors.pipelineLayout, 0, sets[:], offsets[:])
			}
			if !draw.terrainOverlay && !instancesBound {
				vk.CmdBindVertexBuffers(cmd, 1, []vk.Buffer{p.instances.buffer}, []vk.DeviceSize{0})
				instancesBound = true
			}
		} else if draw.raster.EffectKeyframes {
			sets := [2]vk.DescriptorSet{p.sets[set], draw.mesh.effectSet}
			vk.CmdBindDescriptorSets(cmd, vk.PIPELINE_BIND_POINT_GRAPHICS, p.effectLayout, 0, sets[:], offsets[:])
		} else if draw.skinned() && draw.instanceCount != 0 {
			sets := [2]vk.DescriptorSet{p.sets[set], p.crowd.set}
			vk.CmdBindDescriptorSets(cmd, vk.PIPELINE_BIND_POINT_GRAPHICS, p.crowd.layout, 0, sets[:], offsets[:])
		} else {
			vk.CmdBindDescriptorSets(cmd, vk.PIPELINE_BIND_POINT_GRAPHICS, p.layout, 0, p.sets[set:set+1], offsets[:])
		}
		mesh := draw.mesh
		if !geometryBound || mesh != boundMesh {
			vertex, index, indexType := p.streamVertices.buffer, p.streamIndices.buffer, vk.INDEX_TYPE_UINT32
			if mesh != nil {
				vertex, index, indexType = mesh.vertex.buffer, mesh.index.buffer, mesh.indexType
			}
			vk.CmdBindVertexBuffers(cmd, 0, []vk.Buffer{vertex}, []vk.DeviceSize{0})
			vk.CmdBindIndexBuffer(cmd, index, 0, indexType)
			boundMesh, geometryBound = mesh, true
		}
		if draw.indirectCount == 0 {
			instances := max(1, draw.instanceCount)
			if draw.instanceCount != 0 && !draw.skinned() && !instancesBound {
				vk.CmdBindVertexBuffers(cmd, 1, []vk.Buffer{p.instances.buffer}, []vk.DeviceSize{0})
				instancesBound = true
			}
			vk.CmdDrawIndexed(cmd, draw.count, instances, draw.first, draw.baseVertex, uint32(draw.instanceFirst))
			continue
		}
		first, remaining := draw.indirectFirst, draw.indirectCount
		for remaining > 0 {
			count := min(remaining, int(p.device.maxIndirect))
			vk.CmdDrawIndexedIndirect(cmd, p.indirect.buffer, vk.DeviceSize(first*indexedIndirectStride), uint32(count), uint32(indexedIndirectStride))
			first += count
			remaining -= count
		}
	}
}
