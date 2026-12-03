package render

import (
	"log"
	"math"
	"slices"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

const clothScatterCS = `#version 450 core
layout(local_size_x=64) in;
layout(std430, binding=6) writeonly buffer ClothPositions { vec4 positions[]; };
layout(std430, binding=7) readonly buffer ClothUpload { uvec4 uploadData[]; };
void main() {
	uvec4 range = uploadData[gl_WorkGroupID.x];
	for (uint i = gl_LocalInvocationID.x; i < range.z; i += gl_WorkGroupSize.x) {
		positions[range.x+i] = uintBitsToFloat(uploadData[range.y+i]);
	}
}`

const maxClothPositions = 1 << 20

type clothPlacement struct {
	World, View, Projection M4
	Offsets                 [4]int32
}
type clothMaterial struct {
	mesh    *Mesh
	texture *Texture
}
type clothGroup struct {
	material         clothMaterial
	placements       []clothPlacement
	vulkanPlacements []vulkan.MeshInstance
}
type clothSlot struct {
	start   int
	version uint64
}
type clothSpan struct{ start, end int }

// ClothCrowd groups opaque cloth by shared mesh and texture. Vulkan streams
// positions into the active frame, while OpenGL retains each pose until the
// actor's mesh version changes.
type ClothCrowd struct {
	vulkanGeometry     vulkan.StreamedMapGeometry
	vulkanDraws        []vulkan.MapBatchDraw
	vulkanInstances    []vulkan.MeshInstance
	slots              map[uint64]clothSlot
	positions          [][4]float32
	atlases            [2]vertexTexels
	dirty              []clothSpan
	groups             []clothGroup
	materials          map[clothMaterial]int
	packed             []clothPlacement
	scatter            [][4]uint32
	scatterProgram     uint32
	scatterUnavailable bool
	resetSlots         bool
	buffers            [2]uint32
	bytes              [2]int
	Uploaded           int
	UploadOps          int
}

func (b *ClothCrowd) Begin(actors int) {
	b.Uploaded, b.UploadOps = 0, 0
	if len(b.slots)+actors > 2048 || b.resetSlots {
		clear(b.slots)
		b.positions = b.positions[:0]
		b.resetSlots = false
	}
}

func (b *ClothCrowd) Queue(s *Scene3D, mesh *Mesh, texture *Texture, id, version uint64, vertices []Vertex, world M4) bool {
	if s.UsesDX11() {
		if s.dx11ClothBatch == nil || mesh == nil || mesh.Count == 0 || len(vertices) == 0 ||
			len(b.positions)+len(vertices) > maxClothPositions {
			return false
		}
		first := len(b.positions)
		for _, v := range vertices {
			b.positions = append(b.positions, [4]float32{v.Pos[0], v.Pos[1], v.Pos[2], 1})
		}
		view := s.modelView(world)
		group := b.group(clothMaterial{mesh, texture})
		group.placements = append(group.placements, clothPlacement{
			World: world, View: view, Projection: view.Mul(s.projection), Offsets: [4]int32{int32(first)},
		})
		return true
	}
	if s.UsesVulkan() {
		return b.queueVulkan(s, mesh, texture, vertices, world)
	}
	if !sceneStorageSupported && !(gl.Core33 && s.uClothBase >= 0) {
		return false
	}
	if mesh.Count == 0 || len(vertices) == 0 {
		return true
	}
	if b.slots == nil {
		b.slots = make(map[uint64]clothSlot)
	}
	slot, cached := b.slots[id]
	if !cached {
		limit := maxClothPositions
		if gl.Core33 {
			limit = coreCrowdTexels
		}
		if len(b.positions)+len(vertices) > limit {
			b.resetSlots = true
			return false
		}
		slot.start = len(b.positions)
		b.positions = append(b.positions, make([][4]float32, len(vertices))...)
	}
	if !cached || slot.version != version {
		slot.version = version
		b.slots[id] = slot
		for i, v := range vertices {
			b.positions[slot.start+i] = [4]float32{v.Pos[0], v.Pos[1], v.Pos[2], 1}
		}
		b.dirty = append(b.dirty, clothSpan{slot.start, slot.start + len(vertices)})
	}
	view := s.modelView(world)
	group := b.group(clothMaterial{mesh, texture})
	group.placements = append(group.placements, clothPlacement{
		World: world, View: view, Projection: view.Mul(s.depthProjection(s.Proj)), Offsets: [4]int32{int32(slot.start)},
	})
	return true
}

func (b *ClothCrowd) group(material clothMaterial) *clothGroup {
	if b.materials == nil {
		b.materials = make(map[clothMaterial]int)
	}
	i, existed := b.materials[material]
	if !existed {
		i = len(b.materials)
		b.materials[material] = i
		if i == len(b.groups) {
			b.groups = append(b.groups, clothGroup{})
		}
		b.groups[i].material = material
	}
	return &b.groups[i]
}

func (b *ClothCrowd) queueVulkan(s *Scene3D, mesh *Mesh, texture *Texture, vertices []Vertex, world M4) bool {
	if mesh == nil || mesh.vulkan == nil || len(vertices) == 0 {
		return false
	}
	first, positions := s.vulkanFrame.ReserveClothPose(len(vertices))
	if positions == nil {
		return false
	}
	for i := range positions {
		pos := vertices[i].Pos
		positions[i] = [4]float32{pos[0], pos[1], pos[2], 1}
	}
	view := s.modelView(world)
	group := b.group(clothMaterial{mesh, texture})
	group.vulkanPlacements = append(group.vulkanPlacements, vulkan.MeshInstance{
		Model: world, ModelView: view, ModelViewProjection: view.Mul(s.projection), ClothOffset: first,
	})
	b.Uploaded += len(positions) * 16
	return true
}

func (b *ClothCrowd) drawVulkan(s *Scene3D) {
	style := vulkanSceneStyle{alphaRef: .5}
	raster := s.vulkanDrawRaster(style)
	uniforms := s.vulkanUniforms(Identity(), Identity(), Identity(), style, raster.DepthTest)
	b.UploadOps = 1
	frame := s.vulkanFrame
	limit := frame.Device().MapBatchLimit()
	raster.ClothInstanced = true
	b.vulkanGeometry.Crowd = true
	var page *vulkan.MapGeometry
	flush := func() {
		if len(b.vulkanDraws) == 0 {
			return
		}
		frame.AddMapBatch(page, b.vulkanDraws, b.vulkanInstances, uniforms, raster)
		drawCalls++
		clear(b.vulkanDraws)
		b.vulkanDraws, b.vulkanInstances = b.vulkanDraws[:0], b.vulkanInstances[:0]
	}
	for i := range len(b.materials) {
		group := &b.groups[i]
		material, ok := s.vulkanMaterial([8]*Texture{group.material.texture})
		if ok {
			mesh := group.material.mesh.vulkan
			if limit >= 2 && len(b.materials) > 1 {
				if nextPage, geometry, placed := s.vulkanMapPackingFrame.IncludeStreamedCrowdMesh(&b.vulkanGeometry, mesh, 8<<20, 4<<20, s.LimitCrowdUploads); placed {
					if page != nextPage {
						flush()
						page = nextPage
					}
					b.vulkanDraws = append(b.vulkanDraws, vulkan.MapBatchDraw{
						Range: geometry, First: len(b.vulkanInstances), Count: len(group.vulkanPlacements),
						Texture: vulkan.MapBatchTexture{Image: material.Textures[0], Repeat: material.Repeat[0], NearestMip: material.NearestMip[0]},
					})
					b.vulkanInstances = append(b.vulkanInstances, group.vulkanPlacements...)
					if len(b.vulkanDraws) == limit {
						flush()
					}
				} else {
					flush()
					frame.AddClothInstances(mesh, uniforms, material, raster, group.vulkanPlacements)
					drawCalls++
				}
			} else {
				frame.AddClothInstances(mesh, uniforms, material, raster, group.vulkanPlacements)
				drawCalls++
			}
		}
		group.vulkanPlacements = group.vulkanPlacements[:0]
		group.material = clothMaterial{}
	}
	flush()
	clear(b.materials)
}

func (b *ClothCrowd) bufferData(i, size int, data unsafe.Pointer) {
	if b.buffers[i] == 0 {
		gl.CreateBuffers(1, &b.buffers[i])
	}
	gl.NamedBufferData(b.buffers[i], size, data, gl.STREAM_DRAW)
	removeGPUBytes(uint64(b.bytes[i]))
	addGPUBytes(uint64(size))
	b.bytes[i] = size
}

func (b *ClothCrowd) uploadPositions(s *Scene3D) {
	size := len(b.positions) * 16
	if len(b.dirty) == 0 && size <= b.bytes[0] {
		return
	}
	changed := 0
	for _, span := range b.dirty {
		changed += span.end - span.start + 1 // Include the range header.
	}
	if size <= b.bytes[0] && changed*16 < size*3/4 && b.prepareScatter() {
		b.scatter = slices.Grow(b.scatter[:0], changed)[:len(b.dirty)]
		for i, span := range b.dirty {
			b.scatter[i] = [4]uint32{uint32(span.start), uint32(len(b.scatter)), uint32(span.end - span.start)}
			for _, p := range b.positions[span.start:span.end] {
				b.scatter = append(b.scatter, [4]uint32{math.Float32bits(p[0]), math.Float32bits(p[1]), math.Float32bits(p[2]), math.Float32bits(p[3])})
			}
		}
		bytes := len(b.scatter) * 16
		b.bufferData(1, bytes, unsafe.Pointer(&b.scatter[0]))
		gl.BindBufferBase(gl.SHADER_STORAGE_BUFFER, 6, b.buffers[0])
		gl.BindBufferBase(gl.SHADER_STORAGE_BUFFER, 7, b.buffers[1])
		// Wait for earlier shader reads before writing resident slots, then
		// publish the modified slots to the following vertex shader.
		gl.MemoryBarrier(gl.SHADER_STORAGE_BARRIER_BIT)
		gl.UseProgram(b.scatterProgram)
		gl.DispatchCompute(uint32(len(b.dirty)), 1, 1)
		gl.MemoryBarrier(gl.SHADER_STORAGE_BARRIER_BIT)
		gl.UseProgram(s.prog)
		b.Uploaded += bytes
	} else {
		b.bufferData(0, size, unsafe.Pointer(&b.positions[0]))
		b.Uploaded += size
	}
	b.UploadOps++
	b.dirty = b.dirty[:0]
}

func (b *ClothCrowd) prepareScatter() bool {
	if b.scatterProgram != 0 {
		return true
	}
	if b.scatterUnavailable {
		return false
	}
	var err error
	b.scatterProgram, err = computeProgram("cloth positions", clothScatterCS)
	if err != nil {
		log.Printf("Cloth compute upload unavailable: %v", err)
	}
	b.scatterUnavailable = err != nil
	return !b.scatterUnavailable
}

func (b *ClothCrowd) uploadCorePositions() {
	gl.ActiveTexture(gl.TEXTURE0 + 11)
	atlas := &b.atlases[0]
	if len(b.dirty) == 0 {
		gl.BindTexture(gl.TEXTURE_2D, atlas.id)
		return
	}
	positions := len(b.positions)
	dirty := 0
	for _, span := range b.dirty {
		dirty += span.end - span.start
	}
	if vertexTexelRows(positions) > atlas.rows || len(b.dirty) > 8 || dirty >= positions/2 {
		atlas.upload(false, positions, unsafe.Pointer(&b.positions[0]))
		dirty = positions
	} else {
		gl.BindTexture(gl.TEXTURE_2D, atlas.id)
		for _, span := range b.dirty {
			atlas.uploadFloatRange(span.start, span.end-span.start, unsafe.Pointer(&b.positions[span.start]))
		}
	}
	b.Uploaded += dirty * vertexTexelSize
	b.UploadOps++
	b.dirty = b.dirty[:0]
}

func (b *ClothCrowd) Pending() bool { return len(b.materials) != 0 }

func (b *ClothCrowd) Draw(s *Scene3D) {
	count := len(b.materials)
	if count == 0 {
		return
	}
	if s.UsesDX11() {
		if s.dx11Error == nil {
			s.dx11Error = s.dx11ClothBatch(s, b.positions, b.groups[:count])
			if s.dx11Error == nil {
				b.Uploaded += len(b.positions) * 16
				b.UploadOps++
			}
		}
		for i := range count {
			b.groups[i].material = clothMaterial{}
			b.groups[i].placements = b.groups[i].placements[:0]
		}
		clear(b.materials)
		b.positions = b.positions[:0]
		return
	}
	if s.UsesVulkan() {
		b.drawVulkan(s)
		return
	}
	b.packed = b.packed[:0]
	for _, group := range b.groups[:count] {
		b.packed = append(b.packed, group.placements...)
	}
	placementBytes := len(b.packed) * int(unsafe.Sizeof(b.packed[0]))
	placements := unsafe.Pointer(&b.packed[0])
	if gl.Core33 {
		b.uploadCorePositions()
		gl.ActiveTexture(gl.TEXTURE0 + 12)
		b.atlases[1].upload(true, placementBytes/vertexTexelSize, placements)
	} else {
		b.uploadPositions(s)
		b.bufferData(1, placementBytes, placements)
		gl.BindBufferBase(gl.SHADER_STORAGE_BUFFER, 6, b.buffers[0])
		gl.BindBufferBase(gl.SHADER_STORAGE_BUFFER, 7, b.buffers[1])
	}
	gl.Uniform1i(s.uMode, 0)
	gl.Uniform1i(s.uLit, 0)
	gl.Uniform1f(s.uRef, .5)
	gl.Uniform1i(s.uInstanced, 0)
	s.blend(false)
	first := 1
	for i := range count {
		group := &b.groups[i]
		mesh := group.material.mesh
		gl.Uniform1i(s.uClothBase, int32(first))
		bindDiffuse(group.material.texture)
		gl.BindVertexArray(mesh.vao)
		gl.DrawElementsInstanced(gl.TRIANGLES, mesh.Count, mesh.indexType, nil, int32(len(group.placements)))
		drawCalls++
		first += len(group.placements)
		group.placements = group.placements[:0]
		group.material = clothMaterial{}
	}
	gl.Uniform1i(s.uClothBase, 0)
	clear(b.materials)
}

func (b *ClothCrowd) Delete() {
	b.vulkanGeometry.Close()
	if b.scatterProgram != 0 {
		gl.DeleteProgram(b.scatterProgram)
	}
	for i, buffer := range b.buffers {
		if buffer != 0 {
			gl.DeleteBuffers(1, &b.buffers[i])
			removeGPUBytes(uint64(b.bytes[i]))
		}
	}
	for i := range b.atlases {
		b.atlases[i].delete()
	}
	*b = ClothCrowd{}
}

func (b *ClothCrowd) TrimVulkanGeometry() { b.vulkanGeometry.Trim() }
