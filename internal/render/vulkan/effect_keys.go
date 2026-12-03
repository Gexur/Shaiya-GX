package vulkan

import (
	"fmt"
	"unsafe"

	vk "github.com/bbredesen/go-vk"
)

// EffectKeyVertex uses two vec4s to match the shader's storage layout.
type EffectKeyVertex struct {
	Position, UV [4]float32
}

func (d *Device) initEffectKeys() error {
	if d.effectKeyPool != 0 {
		return nil
	}
	const kind = vk.DESCRIPTOR_TYPE_STORAGE_BUFFER
	layout, err := vk.CreateDescriptorSetLayout(d.logical, &vk.DescriptorSetLayoutCreateInfo{
		PBindings: []vk.DescriptorSetLayoutBinding{{Binding: 0, DescriptorType: kind, DescriptorCount: 1, StageFlags: vk.SHADER_STAGE_VERTEX_BIT}},
	}, nil)
	if err != nil {
		return err
	}
	const maxMeshes = 512
	pool, err := vk.CreateDescriptorPool(d.logical, &vk.DescriptorPoolCreateInfo{
		Flags: vk.DESCRIPTOR_POOL_CREATE_FREE_DESCRIPTOR_SET_BIT, MaxSets: maxMeshes,
		PPoolSizes: []vk.DescriptorPoolSize{{Typ: kind, DescriptorCount: maxMeshes}},
	}, nil)
	if err != nil {
		vk.DestroyDescriptorSetLayout(d.logical, layout, nil)
		return err
	}
	d.effectKeyLayout, d.effectKeyPool = layout, pool
	return nil
}

// SetEffectKeys attaches the authored geometry frames once, before any draws.
func (m *Mesh) SetEffectKeys(keys []EffectKeyVertex) error {
	d := m.device
	const stride = int(unsafe.Sizeof(EffectKeyVertex{}))
	if m.closed || m.skinned || m.effectSet != 0 || m.references != 0 || !d.SupportsEffectKeyframes() ||
		len(keys) == 0 || len(keys)%(m.vertexSize/meshStride) != 0 || len(keys) > d.maxStorageRange/stride {
		return fmt.Errorf("invalid Vulkan effect keyframes")
	}
	if err := d.initEffectKeys(); err != nil {
		return err
	}
	data := unsafe.Slice((*byte)(unsafe.Pointer(&keys[0])), len(keys)*stride)
	buffer, err := d.initHostBuffer(data, vk.BUFFER_USAGE_STORAGE_BUFFER_BIT)
	if err != nil {
		return err
	}
	sets, err := vk.AllocateDescriptorSets(d.logical, &vk.DescriptorSetAllocateInfo{
		DescriptorPool: d.effectKeyPool, PSetLayouts: []vk.DescriptorSetLayout{d.effectKeyLayout},
	})
	if err != nil {
		buffer.close(d)
		return err
	}
	vk.UpdateDescriptorSets(d.logical, []vk.WriteDescriptorSet{{
		DstSet: sets[0], DescriptorType: vk.DESCRIPTOR_TYPE_STORAGE_BUFFER,
		PBufferInfo: []vk.DescriptorBufferInfo{{Buffer: buffer.buffer, Rang: vk.DeviceSize(len(data))}},
	}}, nil)
	m.effectKeys, m.effectSet, m.effectKeyBytes = buffer, sets[0], len(data)
	return nil
}

// IncludeEffect packs immutable geometry and its local key table together.
// An existing range keeps the same key offsets across buffer growth.
func (g *MapGeometry) IncludeEffect(mesh *Mesh, vertexLimit, indexLimit int) (MapMeshRange, bool) {
	r, ok := g.Include(mesh, vertexLimit, indexLimit)
	if !ok || mesh.effectKeyBytes == 0 || r.effectKeyCount != 0 {
		return r, ok
	}
	packed := g.packed
	d := packed.device
	used := packed.effectKeyBytes
	size := used + mesh.effectKeyBytes
	const stride = int(unsafe.Sizeof(EffectKeyVertex{}))
	limit := min(32<<20, d.maxStorageRange)
	if size > limit || !g.reserve(&packed.effectKeys, &g.effectKeyCapacity, used, size, limit, vk.BUFFER_USAGE_STORAGE_BUFFER_BIT) {
		return MapMeshRange{}, false
	}
	if packed.effectSet == 0 {
		sets, err := vk.AllocateDescriptorSets(d.logical, &vk.DescriptorSetAllocateInfo{
			DescriptorPool: d.effectKeyPool, PSetLayouts: []vk.DescriptorSetLayout{d.effectKeyLayout},
		})
		if err != nil {
			return MapMeshRange{}, false
		}
		packed.effectSet = sets[0]
	}
	// Reserve waits for submitted frames before replacing a bound buffer.
	// Update the descriptor only if it has acquired a new buffer handle.
	if packed.effectKeyBound != packed.effectKeys.buffer {
		vk.UpdateDescriptorSets(d.logical, []vk.WriteDescriptorSet{{
			DstSet: packed.effectSet, DescriptorType: vk.DESCRIPTOR_TYPE_STORAGE_BUFFER,
			PBufferInfo: []vk.DescriptorBufferInfo{{Buffer: packed.effectKeys.buffer, Rang: vk.DeviceSize(g.effectKeyCapacity)}},
		}}, nil)
		packed.effectKeyBound = packed.effectKeys.buffer
	}
	if !d.copyMapped(mesh.effectKeys, packed.effectKeys, mesh.effectKeyBytes, used) {
		return MapMeshRange{}, false
	}
	r.effectKeyBase, r.effectKeyCount = used/stride, mesh.effectKeyBytes/stride
	packed.effectKeyBytes = size
	g.meshes[mesh] = r
	return r, true
}
