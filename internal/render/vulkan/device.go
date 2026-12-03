// Package vulkan owns the Vulkan devices and resources used by the GX renderer.
package vulkan

import (
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"unsafe"

	vk "github.com/bbredesen/go-vk"
)

const validationLayer = "VK_LAYER_KHRONOS_validation"

// Device owns an instance, graphics queue and a command pool for synchronous work.
// Calls on a Device must be serialized by the render thread.
type Device struct {
	instance        vk.Instance
	surface         vk.SurfaceKHR
	physical        vk.PhysicalDevice
	logical         vk.Device
	queue           vk.Queue
	family          uint32
	commands        commandStream
	lastPresent     *commandStream
	name            string
	bc              bool
	clip            bool
	maxIndirect     uint32
	mapBatches      bool
	vertexTint      bool
	effectBatches   bool
	effectKeyframes bool
	effectKeyLayout vk.DescriptorSetLayout
	effectKeyPool   vk.DescriptorPool

	batchTextures bool
	// deviceGeometry keeps meshes in device memory (discrete adapters).
	deviceGeometry bool
	geometry       geometryBatch
	freeChunks     []allocation
	uploads        textureUploadBatch
	freeUploads    []textureUploadBatch

	maxStorageRange int
	software        bool
	memory          vk.PhysicalDeviceMemoryProperties
	blocks          map[memoryPoolKey][]*memoryBlock
	gpuBytes        uint64
	gpuCapacity     uint64
}

// Open initializes Vulkan 1.3 for rendering without a surface.
func Open(validation bool) (*Device, error) {
	return openDevice(validation, surfaceFactory{})
}

type surfaceFactory struct {
	extensions []string
	create     func(vk.Instance) (vk.SurfaceKHR, error)
}

func openDevice(validation bool, surface surfaceFactory) (*Device, error) {
	version, err := loaderVersion()
	if err != nil {
		return nil, err
	}
	if version < vk.API_VERSION_1_3 {
		return nil, fmt.Errorf("Vulkan 1.3 is required, loader offers %d.%d", vk.API_VERSION_MAJOR(version), vk.API_VERSION_MINOR(version))
	}
	info := vk.InstanceCreateInfo{PApplicationInfo: &vk.ApplicationInfo{
		PApplicationName: "Shaiya GX", ApiVersion: vk.API_VERSION_1_3,
	}, PpEnabledExtensionNames: surface.extensions}
	if validation {
		info.PpEnabledLayerNames = []string{validationLayer}
	}
	instance, err := vk.CreateInstance(&info, nil)
	if err != nil {
		return nil, fmt.Errorf("create Vulkan instance: %w", err)
	}
	d := &Device{instance: instance}
	if surface.create != nil {
		d.surface, err = surface.create(instance)
		if err != nil {
			d.Close()
			return nil, fmt.Errorf("create Vulkan window surface: %w", err)
		}
	}
	if err := d.openGraphicsQueue(); err != nil {
		d.Close()
		return nil, err
	}
	if err := d.openCommands(); err != nil {
		d.Close()
		return nil, err
	}
	return d, nil
}

// The binding panics at symbol resolution if the system loader is missing
// or so old that vkEnumerateInstanceVersion does not exist.
func loaderVersion() (version uint32, err error) {
	defer func() {
		if failure := recover(); failure != nil {
			err = fmt.Errorf("load Vulkan 1.3: %v", failure)
		}
	}()
	return vk.EnumerateInstanceVersion()
}

type adapter struct {
	handle vk.PhysicalDevice
	props  vk.PhysicalDeviceProperties
}

func (d *Device) openGraphicsQueue() error {
	physical, err := vk.EnumeratePhysicalDevices(d.instance)
	if err != nil {
		return fmt.Errorf("enumerate Vulkan adapters: %w", err)
	}
	var adapters []adapter
	for _, handle := range physical {
		props := vk.GetPhysicalDeviceProperties(handle)
		if props.ApiVersion >= vk.API_VERSION_1_3 {
			adapters = append(adapters, adapter{handle, props})
		}
	}
	slices.SortStableFunc(adapters, func(a, b adapter) int {
		return gpuPriority(b.props.DeviceType) - gpuPriority(a.props.DeviceType)
	})
	var failures []error
	for _, candidate := range adapters {
		for i, queue := range vk.GetPhysicalDeviceQueueFamilyProperties(candidate.handle) {
			if queue.QueueCount == 0 || queue.QueueFlags&vk.QUEUE_GRAPHICS_BIT == 0 {
				continue
			}
			if d.surface != 0 {
				supported, err := vk.GetPhysicalDeviceSurfaceSupportKHR(candidate.handle, uint32(i), d.surface)
				if err != nil {
					failures = append(failures, fmt.Errorf("%s presentation support: %w", candidate.props.DeviceName, err))
					break
				}
				if !supported {
					continue
				}
			}
			if err := d.openAdapter(candidate, uint32(i)); err != nil {
				failures = append(failures, fmt.Errorf("%s: %w", candidate.props.DeviceName, err))
				break
			}
			return nil
		}
	}
	return fmt.Errorf("no Vulkan 1.3 graphics queue with dynamic rendering and synchronization2: %w",
		errors.Join(append(failures, errors.New("no suitable device"))...))
}

func gpuPriority(kind vk.PhysicalDeviceType) int {
	switch kind {
	case vk.PHYSICAL_DEVICE_TYPE_DISCRETE_GPU:
		return 3
	case vk.PHYSICAL_DEVICE_TYPE_INTEGRATED_GPU:
		return 2
	case vk.PHYSICAL_DEVICE_TYPE_CPU:
		return 0
	default:
		return 1
	}
}

func (d *Device) openAdapter(candidate adapter, family uint32) error {
	supported := vk.GetPhysicalDeviceFeatures(candidate.handle)
	limits := candidate.props.Limits
	mapBatches := supported.MultiDrawIndirect && supported.DrawIndirectFirstInstance && supported.ShaderSampledImageArrayDynamicIndexing &&
		limits.MaxDrawIndirectCount >= 2 && limits.MaxVertexInputAttributes >= 17 &&
		min(limits.MaxPerStageDescriptorSampledImages, limits.MaxPerStageDescriptorSamplers) >= sceneTextureCount+MapBatchTextures
	features := (&vk.PhysicalDeviceVulkan13Features{
		DynamicRendering: true,
		Synchronization2: true,
	}).Vulkanize()
	info := vk.DeviceCreateInfo{
		PNext: unsafe.Pointer(features),
		PEnabledFeatures: &vk.PhysicalDeviceFeatures{
			TextureCompressionBC:                   supported.TextureCompressionBC,
			ShaderClipDistance:                     supported.ShaderClipDistance,
			MultiDrawIndirect:                      supported.MultiDrawIndirect,
			DrawIndirectFirstInstance:              mapBatches,
			ShaderSampledImageArrayDynamicIndexing: mapBatches,
		},
		PQueueCreateInfos: []vk.DeviceQueueCreateInfo{{
			QueueFamilyIndex: family,
			PQueuePriorities: []float32{1},
		}},
	}
	if d.surface != 0 {
		info.PpEnabledExtensionNames = []string{vk.KHR_SWAPCHAIN_EXTENSION_NAME}
	}
	logical, err := vk.CreateDevice(candidate.handle, &info, nil)
	if err != nil {
		return err
	}
	d.physical, d.logical, d.family, d.name = candidate.handle, logical, family, candidate.props.DeviceName
	d.software = candidate.props.DeviceType == vk.PHYSICAL_DEVICE_TYPE_CPU
	d.deviceGeometry = candidate.props.DeviceType == vk.PHYSICAL_DEVICE_TYPE_DISCRETE_GPU && os.Getenv("GX_VK_HOST_GEOMETRY") != "1"
	d.memory = vk.GetPhysicalDeviceMemoryProperties(d.physical)
	for _, heap := range d.memory.MemoryHeaps[:d.memory.MemoryHeapCount] {
		if heap.Flags&vk.MEMORY_HEAP_DEVICE_LOCAL_BIT != 0 {
			d.gpuCapacity += uint64(heap.Size)
		}
	}
	d.bc, d.clip = supported.TextureCompressionBC, supported.ShaderClipDistance
	if supported.MultiDrawIndirect {
		d.maxIndirect = candidate.props.Limits.MaxDrawIndirectCount
	}
	d.mapBatches = mapBatches
	d.vertexTint = limits.MaxVertexInputAttributes >= 17
	d.effectKeyframes = limits.MaxVertexInputAttributes >= 18
	d.effectBatches = mapBatches && d.effectKeyframes
	d.maxStorageRange = int(min(uint64(limits.MaxStorageBufferRange), uint64(math.MaxInt)))
	d.queue = vk.GetDeviceQueue(logical, family, 0)
	return nil
}

type commandStream struct {
	pool     vk.CommandPool
	command  vk.CommandBuffer
	fence    vk.Fence
	active   bool
	uploads  textureUploadBatch
	geometry geometryBatch
	retired  []allocation
}

func (d *Device) openCommands() error { return d.initCommands(&d.commands) }

func (d *Device) initCommands(stream *commandStream) error {
	var err error
	stream.pool, err = vk.CreateCommandPool(d.logical, &vk.CommandPoolCreateInfo{
		Flags: vk.COMMAND_POOL_CREATE_TRANSIENT_BIT, QueueFamilyIndex: d.family,
	}, nil)
	if err != nil {
		return fmt.Errorf("create Vulkan command pool: %w", err)
	}
	commands, err := vk.AllocateCommandBuffers(d.logical, &vk.CommandBufferAllocateInfo{
		CommandPool: stream.pool, Level: vk.COMMAND_BUFFER_LEVEL_PRIMARY, CommandBufferCount: 1,
	})
	if err != nil {
		return fmt.Errorf("allocate Vulkan command buffer: %w", err)
	}
	stream.command = commands[0]
	stream.fence, err = vk.CreateFence(d.logical, &vk.FenceCreateInfo{}, nil)
	if err != nil {
		return fmt.Errorf("create Vulkan fence: %w", err)
	}
	return nil
}

func (d *Device) closeCommands(stream *commandStream) {
	stream.uploads.complete(d)
	stream.geometry.complete(d)
	stream.releaseRetired(d)
	if stream.fence != 0 {
		vk.DestroyFence(d.logical, stream.fence, nil)
	}
	if stream.pool != 0 {
		vk.DestroyCommandPool(d.logical, stream.pool, nil)
	}
	*stream = commandStream{}
}

func (s *commandStream) releaseRetired(d *Device) {
	for i := range s.retired {
		s.retired[i].close(d)
	}
	s.retired = s.retired[:0]
}

func (d *Device) retireBuffer(buffer allocation) {
	// All graphics submit to one queue. Its most recent presentation fence
	// covers older commands that may still bind the replaced buffer.
	if stream := d.lastPresent; buffer.buffer != 0 && stream != nil && stream.active {
		stream.retired = append(stream.retired, buffer)
		return
	}
	buffer.close(d)
}

// Name reports the selected adapter name.
func (d *Device) Name() string { return d.name }

func (d *Device) Software() bool { return d.software }

func (d *Device) MapBatchLimit() int {
	if !d.mapBatches {
		return 0
	}
	return int(min(d.maxIndirect, MapBatchTextures))
}

// MapAssetBatchLimit separates the indirect command limit from the sixteen
// sampler slots. Map assets may reuse one texture across many commands.
func (d *Device) MapAssetBatchLimit() int {
	if !d.mapBatches {
		return 0
	}
	return int(min(d.maxIndirect, 256))
}

// SupportsEffectBatches reports support for the tint and texture slot attributes.
func (d *Device) SupportsEffectBatches() bool { return d.effectBatches }

func (d *Device) SupportsEffectKeyframes() bool { return d.effectKeyframes }

// SupportsInstanceColor reports whether a rigid instance can carry a tint.
func (d *Device) SupportsInstanceColor() bool { return d.vertexTint }

func (d *Device) GPUMemory() (used, capacity uint64) { return d.gpuBytes, d.gpuCapacity }

// Close releases the device after all previously submitted work finishes.
func (d *Device) Close() {
	if d.logical != 0 {
		_ = vk.DeviceWaitIdle(d.logical)
		d.closeCommands(&d.commands)
		d.uploads.complete(d)
		d.geometry.complete(d)
		for i := range d.freeChunks {
			d.freeChunks[i].close(d)
		}
		for i := range d.freeUploads {
			d.freeUploads[i].close(d)
		}
		if d.effectKeyPool != 0 {
			vk.DestroyDescriptorPool(d.logical, d.effectKeyPool, nil)
		}
		if d.effectKeyLayout != 0 {
			vk.DestroyDescriptorSetLayout(d.logical, d.effectKeyLayout, nil)
		}
		d.releaseBlocks()
		vk.DestroyDevice(d.logical, nil)
	}
	if d.instance != 0 {
		if d.surface != 0 {
			vk.DestroySurfaceKHR(d.instance, d.surface, nil)
		}
		vk.DestroyInstance(d.instance, nil)
	}
	*d = Device{}
}

func (d *Device) execute(record func(vk.CommandBuffer)) error {
	return d.submitAndWait(vk.SubmitInfo2{}, record)
}

func (d *Device) submitAndWait(info vk.SubmitInfo2, record func(vk.CommandBuffer)) error {
	if err := d.waitCommands(&d.commands); err != nil {
		return err
	}
	if err := d.submit(&d.commands, info, record); err != nil {
		return err
	}
	return d.waitCommands(&d.commands)
}

func (d *Device) submit(stream *commandStream, info vk.SubmitInfo2, record func(vk.CommandBuffer)) error {
	if err := vk.ResetCommandPool(d.logical, stream.pool, 0); err != nil {
		return fmt.Errorf("reset Vulkan command pool: %w", err)
	}
	if err := vk.BeginCommandBuffer(stream.command, &vk.CommandBufferBeginInfo{
		Flags: vk.COMMAND_BUFFER_USAGE_ONE_TIME_SUBMIT_BIT,
	}); err != nil {
		return fmt.Errorf("begin Vulkan command buffer: %w", err)
	}
	d.uploads.record(stream.command)
	d.geometry.record(stream.command)
	if record != nil {
		record(stream.command)
	}
	if err := vk.EndCommandBuffer(stream.command); err != nil {
		return fmt.Errorf("end Vulkan command buffer: %w", err)
	}
	if err := vk.ResetFences(d.logical, []vk.Fence{stream.fence}); err != nil {
		return fmt.Errorf("reset Vulkan fence: %w", err)
	}
	info.PCommandBufferInfos = []vk.CommandBufferSubmitInfo{{CommandBuffer: stream.command}}
	if err := vk.QueueSubmit2(d.queue, []vk.SubmitInfo2{info}, stream.fence); err != nil {
		return fmt.Errorf("submit Vulkan commands: %w", err)
	}
	stream.active = true
	stream.uploads, d.uploads = d.uploads, textureUploadBatch{}
	stream.geometry, d.geometry = d.geometry, geometryBatch{}
	return nil
}

func (d *Device) waitCommands(stream *commandStream) error {
	if !stream.active {
		return nil
	}
	if err := vk.WaitForFences(d.logical, []vk.Fence{stream.fence}, true, math.MaxUint64); err != nil {
		return fmt.Errorf("wait for Vulkan commands: %w", err)
	}
	stream.active = false
	stream.uploads.complete(d)
	stream.geometry.complete(d)
	stream.releaseRetired(d)
	return nil
}

type frameSubmission struct {
	device   *Device
	commands commandStream
	frame    *Frame
}

func (s *frameSubmission) wait() error {
	if s.device == nil {
		return nil
	}
	if err := s.device.waitCommands(&s.commands); err != nil {
		return err
	}
	if s.frame != nil {
		frame := s.frame
		s.frame = nil
		frame.finish()
	}
	return nil
}
