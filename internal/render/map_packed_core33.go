package render

import (
	"fmt"
	"log"
	"math"
	"slices"
	"time"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

const packedMapTextureCount = 16
const packedMapRecordTexels = 4
const coreMapUploadBytes = 384 << 10
const coreMapVertexBytes = 64 << 20
const coreMapIndexBytes = 16 << 20

// The atlas shader addresses rows with a shift of ten bits.
const packedMapAtlasWidth = 1 << 10
const packedMapAtlasBytesPerRow = packedMapAtlasWidth * 16

const packedMapVS = `#version 330 core
layout(location=0) in vec3 position;
layout(location=1) in vec3 normal;
layout(location=2) in vec2 uv;
layout(location=3) in vec2 uv2;
layout(location=4) in uint record;
uniform usampler2D placements;
uvec4 poseTexel(int i) { return texelFetch(placements,ivec2(i&1023,i>>10),0); }
uniform mat4 view, projection;
uniform vec4 cameraEye;
uniform uint imageIDs[16];
uniform int imageCount;
uniform vec4 clipPlane;
uniform vec3 lightDir;
uniform float ambient;
out vec2 vUV, vUV2;
out float vDepth, vDiffuse;
flat out vec4 vMaterial;
int imageSlot(uint id) {
	for (int slot=0; slot<imageCount; slot++) {
		if (imageIDs[slot]==id) return slot;
	}
	return 0;
}
void main() {
	int i=int(record)*4;
	uvec4 x=poseTexel(i), y=poseTexel(i+1);
	uvec4 z=poseTexel(i+2), t=poseTexel(i+3);
	mat4 world=mat4(vec4(uintBitsToFloat(x.xyz),0),vec4(uintBitsToFloat(y.xyz),0),
	                vec4(uintBitsToFloat(z.xyz),0),vec4(uintBitsToFloat(t.xyz),1));
	uvec4 material=uvec4(x.w,y.w,z.w,t.w);
	vec4 absolute=world*vec4(position,1);
	vec4 eyeSpace;
	if (cameraEye.w==0.0) {
		eyeSpace=view*absolute;
	} else {
		vec3 delta=mat3(view)*(world[3].xyz-cameraEye.xyz);
		eyeSpace=vec4(mat3(view)*(mat3(world)*position)+delta,1.0);
	}
	gl_Position=projection*eyeSpace;
	vDepth=eyeSpace.z;
	float lighting=uintBitsToFloat(material.w);
	bool cull=lighting>0.0;
	if (cull) lighting-=4.0;
	bool clipped=any(notEqual(clipPlane,vec4(0.0)));
	vDiffuse=1.0;
	if (clipped || lighting==-1.0) {
		if (clipped) gl_ClipDistance[0]=dot(absolute,clipPlane);
		if (lighting==-1.0) {
			vec3 n=normalize((world*vec4(normal,0)).xyz);
			vDiffuse=clamp(ambient+max(0.0,dot(n,-normalize(lightDir))),0.0,1.0);
		}
	}
	vMaterial=vec4(imageSlot(material.x), lighting, uintBitsToFloat(material.z), cull ? 1.0 : 0.0);
	if (lighting==0.0) vMaterial.y=float(imageSlot(material.y));
	vUV=uv; vUV2=uv2;
}
`

const packedMapFS = `#version 330 core
uniform sampler2D images[16];
uniform vec3 fogColor;
uniform vec2 fogRange;
in vec2 vUV, vUV2;
in float vDepth, vDiffuse;
flat in vec4 vMaterial;
out vec4 frag;
vec4 sampleMaterial(int slot, vec2 uv, vec2 dx, vec2 dy) {
	switch(slot) {
	case 0:return textureGrad(images[0],uv,dx,dy);
	case 1:return textureGrad(images[1],uv,dx,dy);
	case 2:return textureGrad(images[2],uv,dx,dy);
	case 3:return textureGrad(images[3],uv,dx,dy);
	case 4:return textureGrad(images[4],uv,dx,dy);
	case 5:return textureGrad(images[5],uv,dx,dy);
	case 6:return textureGrad(images[6],uv,dx,dy);
	case 7:return textureGrad(images[7],uv,dx,dy);
	case 8:return textureGrad(images[8],uv,dx,dy);
	case 9:return textureGrad(images[9],uv,dx,dy);
	case 10:return textureGrad(images[10],uv,dx,dy);
	case 11:return textureGrad(images[11],uv,dx,dy);
	case 12:return textureGrad(images[12],uv,dx,dy);
	case 13:return textureGrad(images[13],uv,dx,dy);
	case 14:return textureGrad(images[14],uv,dx,dy);
	default:return textureGrad(images[15],uv,dx,dy);
	}
}
void main() {
	vec2 dx=dFdx(vUV), dy=dFdy(vUV), dx2=dFdx(vUV2), dy2=dFdy(vUV2);
	// The packed pass uses CCW as its reference; native culled parts keep CW.
	if (vMaterial.w != 0.0 && gl_FrontFacing) discard;
	vec4 color=sampleMaterial(int(vMaterial.x),vUV,dx,dy);
	if (color.a <= vMaterial.z) discard;
	if (vMaterial.y >= 0.0)
		color.rgb *= sampleMaterial(int(vMaterial.y),vUV2,dx2,dy2).rgb;
	else if (vMaterial.y == -1.0)
		color.rgb *= vDiffuse;
	if (fogRange.y > fogRange.x) {
		float f=clamp((fogRange.y-vDepth)/(fogRange.y-fogRange.x),0.0,1.0);
		color.rgb=mix(fogColor,color.rgb,f);
	}
	frag=color;
}
`

type packedMapShader struct {
	tried                               bool
	program                             uint32
	clip, light, ambient, fog, fogRange int32
	imageIDs, imageCount                int32
	view, projection, eye               int32
	recordLimit, atlasHeight            int
}

func (p *packedMapShader) init(translucent bool) error {
	name := "packed map"
	if translucent {
		name = "packed translucent map"
	}
	// Integer 2D textures keep placement reads consistent on Zink and
	// avoid the smaller texture-buffer capacity of some 3.3 drivers.
	var maxSize int32
	gl.GetIntegerv(gl.MAX_TEXTURE_SIZE, &maxSize)
	if maxSize < packedMapAtlasWidth {
		return fmt.Errorf("map placement atlas requires a %d-texel texture, driver reports %d", packedMapAtlasWidth, maxSize)
	}
	p.atlasHeight = min(int(maxSize), 4096)
	p.recordLimit = packedMapAtlasWidth / packedMapRecordTexels * p.atlasHeight
	program, err := Program(name, packedMapVS, packedMapFS)
	if err != nil {
		return err
	}
	p.program = program
	location := func(name string) int32 { return gl.GetUniformLocation(program, gl.Str(name+"\x00")) }
	p.clip, p.light, p.ambient = location("clipPlane"), location("lightDir"), location("ambient")
	p.fog, p.fogRange = location("fogColor"), location("fogRange")
	p.view, p.projection, p.eye = location("view"), location("projection"), location("cameraEye")
	p.imageIDs, p.imageCount = location("imageIDs[0]"), location("imageCount")
	var old int32
	gl.GetIntegerv(gl.CURRENT_PROGRAM, &old)
	gl.UseProgram(program)
	var units [packedMapTextureCount]int32
	for i := range units {
		units[i] = int32(i)
	}
	gl.Uniform1iv(location("images[0]"), int32(len(units)), &units[0])
	gl.Uniform1i(location("placements"), packedMapTextureCount)
	gl.UseProgram(uint32(old))
	return nil
}

type packedMapMaterial struct {
	mesh              *Mesh
	texture, lightmap *Texture
	unlit, cull       bool
	alpha             float32
}

type packedMapKey struct {
	packedMapMaterial
	placement uint32
}

type packedMapLocation struct {
	vertex int32
	index  uintptr
	record uint32
}

type mapStorage struct {
	id         uint32
	size, used int
}

// Give cached geometry stable offsets for the lifetime of the cache.
func (b *mapStorage) allocate(size int) {
	gl.GenBuffers(1, &b.id)
	gl.NamedBufferData(b.id, size, nil, gl.STATIC_DRAW)
	addGPUBytes(uint64(size))
	b.size = size
}

func copyMapBuffer(from, to uint32, fromOffset, toOffset, size int) {
	gl.BindBuffer(gl.COPY_READ_BUFFER, from)
	gl.BindBuffer(gl.COPY_WRITE_BUFFER, to)
	gl.CopyBufferSubData(gl.COPY_READ_BUFFER, gl.COPY_WRITE_BUFFER, fromOffset, toOffset, size)
	gl.BindBuffer(gl.COPY_READ_BUFFER, 0)
	gl.BindBuffer(gl.COPY_WRITE_BUFFER, 0)
}

func (b *mapStorage) close() {
	if b.id != 0 {
		gl.DeleteBuffers(1, &b.id)
		removeGPUBytes(uint64(b.size))
	}
}

type packedMapRun struct {
	serial       mapDraw
	start        int
	kind         uint32
	textures     [packedMapTextureCount]*Texture
	textureCount int
}

func (r *packedMapRun) texture(t *Texture) (int, bool) {
	if t == nil {
		return -1, true
	}
	for i := 0; i < r.textureCount; i++ {
		if r.textures[i] == t {
			return i, true
		}
	}
	if r.textureCount == len(r.textures) {
		return 0, false
	}
	i := r.textureCount
	r.textureCount++
	r.textures[i] = t
	return i, true
}

type packedMap struct {
	vertices, indices, attributes mapStorage
	vao                           uint32
	passes                        [2]packedMapPass
	poses                         packedMapPoses
	bound                         [3]uint32
	locations                     map[packedMapMaterial]map[uint32]packedMapLocation
	locationCount                 int
	newBytes                      int
	vertexLimit, indexLimit       int
	packUntil                     time.Time
	indexOffsets                  map[*Mesh]int
	attributeData                 []uint32
}

type packedMapVisible struct {
	key      packedMapKey
	location packedMapLocation
}

type packedMapPoses struct {
	texture   uint32
	atlasRows int
	records   [][packedMapRecordTexels * 4]float32
	valid     []bool
	lo, hi    int
}

// Each camera keeps its own draw order over the shared placement buffer.
type packedMapPass struct {
	visible     []packedMapVisible
	draws       []mapDraw
	ids         []uint32
	translucent bool
	complete    bool
	counts      []int32
	offsets     []uintptr
	bases       []int32
	runs        []packedMapRun
}

func (p *packedMapPass) location(batch *packedMap, index int, key packedMapKey, locations map[uint32]packedMapLocation, maxRecords int) (packedMapLocation, bool) {
	if index < len(p.visible) && p.visible[index].key == key {
		return p.visible[index].location, true
	}
	location, ok := batch.location(key, locations, maxRecords)
	if ok {
		entry := packedMapVisible{key, location}
		if index == len(p.visible) {
			p.visible = append(p.visible, entry)
		} else {
			p.visible[index] = entry
		}
	}
	return location, ok
}

func (p *packedMapPoses) set(record int, world *M4, key *packedMapKey) {
	if n := record + 1 - len(p.records); n > 0 {
		p.records = slices.Grow(p.records, n)[:record+1]
		p.valid = slices.Grow(p.valid, n)[:record+1]
		clear(p.valid[record+1-n:])
	}
	// Leave each row's fourth component available for material data.
	data := &p.records[record]
	if p.valid[record] && *(*[3]float32)(data[0:3]) == *(*[3]float32)(world[0:3]) &&
		*(*[3]float32)(data[4:7]) == *(*[3]float32)(world[4:7]) &&
		*(*[3]float32)(data[8:11]) == *(*[3]float32)(world[8:11]) &&
		*(*[3]float32)(data[12:15]) == *(*[3]float32)(world[12:15]) {
		return
	}
	p.valid[record] = true
	p.lo, p.hi = min(p.lo, record), max(p.hi, record+1)
	for i := 0; i < 16; i += 4 {
		copy(data[i:i+3], world[i:i+3])
	}
	data[3], data[7] = math.Float32frombits(diffuseTexture(key.texture).ID), 0
	data[11], data[15] = key.alpha, -1
	if key.lightmap != nil {
		data[7], data[11], data[15] = math.Float32frombits(key.lightmap.ID), NativeWorldAlphaRef(true), 0
	} else if key.unlit {
		data[15] = -2
	}
	if key.cull {
		// Keep the face rule in the material record so mixed runs retain order.
		data[15] += 4
	}
}

func (p *packedMapPoses) bind(maxRows int) {
	const recordsPerRow = packedMapAtlasWidth / packedMapRecordTexels
	gl.ActiveTexture(gl.TEXTURE0 + packedMapTextureCount)
	if p.texture == 0 {
		gl.GenTextures(1, &p.texture)
		gl.BindTexture(gl.TEXTURE_2D, p.texture)
		gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
		gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	} else {
		gl.BindTexture(gl.TEXTURE_2D, p.texture)
	}
	rows := (len(p.records) + recordsPerRow - 1) / recordsPerRow
	if rows > p.atlasRows {
		capacity := min(maxRows, max(rows, max(16, p.atlasRows*2)))
		gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA32UI, packedMapAtlasWidth, int32(capacity), 0, gl.RGBA_INTEGER, gl.UNSIGNED_INT, nil)
		removeGPUBytes(uint64(p.atlasRows * packedMapAtlasBytesPerRow))
		addGPUBytes(uint64(capacity * packedMapAtlasBytesPerRow))
		p.atlasRows = capacity
		p.lo, p.hi = 0, len(p.records)
	}
	if p.lo < p.hi {
		// Upload whole dirty rows, then the populated part of the last row.
		firstRow, endRow := p.lo/recordsPerRow, p.hi/recordsPerRow
		if firstRow < endRow {
			gl.TexSubImage2D(gl.TEXTURE_2D, 0, 0, int32(firstRow), packedMapAtlasWidth, int32(endRow-firstRow), gl.RGBA_INTEGER, gl.UNSIGNED_INT, unsafe.Pointer(&p.records[firstRow*recordsPerRow]))
		}
		if remainder := p.hi % recordsPerRow; remainder != 0 {
			gl.TexSubImage2D(gl.TEXTURE_2D, 0, 0, int32(endRow), int32(remainder*packedMapRecordTexels), 1, gl.RGBA_INTEGER, gl.UNSIGNED_INT, unsafe.Pointer(&p.records[endRow*recordsPerRow]))
		}
	}
	p.lo, p.hi = len(p.records), 0
}

func (p *packedMapPoses) close() {
	if p.texture != 0 {
		gl.DeleteTextures(1, &p.texture)
	}
	removeGPUBytes(uint64(p.atlasRows * packedMapAtlasBytesPerRow))
}

func (p *packedMap) location(key packedMapKey, locations map[uint32]packedMapLocation, maxRecords int) (packedMapLocation, bool) {
	if loc, ok := locations[key.placement]; ok {
		return loc, true
	}
	m := key.mesh
	indexBytes := int(m.Count) * int(m.indexBytes)
	vertexBytes := int(m.bytes) - indexBytes
	if !m.immutable || vertexBytes <= 0 || vertexBytes%vertexSize != 0 || indexBytes <= 0 || p.locationCount >= maxRecords ||
		p.vertices.used+vertexBytes > p.vertexLimit || !p.canPack() {
		return packedMapLocation{}, false
	}
	indexOffset, resident := p.indexOffsets[m]
	if !resident {
		indexOffset = (p.indices.used + 3) &^ 3
		if indexOffset+indexBytes > p.indexLimit {
			return packedMapLocation{}, false
		}
		if p.indices.id == 0 {
			p.indices.allocate(p.indexLimit)
		}
		copyMapBuffer(m.ebo, p.indices.id, 0, indexOffset, indexBytes)
		p.indices.used = indexOffset + indexBytes
		if p.indexOffsets == nil {
			p.indexOffsets = make(map[*Mesh]int)
		}
		p.indexOffsets[m] = indexOffset
	}
	loc := packedMapLocation{int32(p.vertices.used / vertexSize), uintptr(indexOffset), uint32(p.locationCount)}
	vertexCount := vertexBytes / vertexSize
	attrBytes := vertexCount * 4
	if p.vertices.id == 0 {
		p.vertices.allocate(p.vertexLimit)
		p.attributes.allocate(p.vertexLimit / vertexSize * 4)
	}
	copyMapBuffer(m.vbo, p.vertices.id, 0, p.vertices.used, vertexBytes)
	if cap(p.attributeData) < vertexCount {
		p.attributeData = make([]uint32, vertexCount)
	}
	data := p.attributeData[:vertexCount]
	for i := range data {
		data[i] = loc.record
	}
	gl.NamedBufferSubData(p.attributes.id, p.attributes.used, attrBytes, unsafe.Pointer(&data[0]))
	p.vertices.used += vertexBytes
	p.attributes.used += attrBytes
	locations[key.placement] = loc
	p.locationCount++
	p.newBytes += vertexBytes
	return loc, true
}

func (p *packedMap) beginUpload() {
	p.newBytes = 0
	p.packUntil = time.Now().Add(time.Millisecond)
}

func (p *packedMap) canPack() bool {
	return p.newBytes < 32<<10 || p.newBytes < coreMapUploadBytes && time.Now().Before(p.packUntil)
}

func (b *MapBatch) beginPackedMapUpload() {
	if b.packedEquipment {
		b.packed.vertexLimit, b.packed.indexLimit = 4<<20, 1<<20
	} else {
		b.packed.vertexLimit, b.packed.indexLimit = coreMapVertexBytes, coreMapIndexBytes
	}
	b.packed.beginUpload()
}

func (b *MapBatch) BeginCoreMapWarmup() { b.beginPackedMapUpload() }

// WarmCoreMapPlacement caches an opaque resident placement without submitting it.
func (b *MapBatch) WarmCoreMapPlacement(s *Scene3D, mesh *Mesh, texture *Texture, placement uint32, alpha float32) bool {
	shader := &s.packedMapProgram
	p := &b.packed
	if shader.program == 0 {
		return false
	}
	if mesh == nil || !mesh.immutable {
		return true
	}
	if !p.canPack() {
		return false
	}
	material := packedMapMaterial{mesh: mesh, texture: texture, cull: mesh.CullBack, alpha: alpha}
	loc, ok := p.materialLocation(packedMapKey{material, placement}, shader.recordLimit)
	if ok {
		p.poses.set(int(loc.record), &b.Transforms[placement], &packedMapKey{material, placement})
	}
	return p.canPack()
}

func (p *packedMap) materialLocation(key packedMapKey, limit int) (packedMapLocation, bool) {
	if p.locations == nil {
		p.locations = make(map[packedMapMaterial]map[uint32]packedMapLocation)
	}
	locations := p.locations[key.packedMapMaterial]
	if locations == nil {
		locations = make(map[uint32]packedMapLocation)
		p.locations[key.packedMapMaterial] = locations
	}
	return p.location(key, locations, limit)
}

func (b *MapBatch) drawPacked(s *Scene3D, translucent bool) bool {
	if s.UsesVulkan() || !gl.Core33 || s.Shadow || len(b.draws) < 4 {
		return false
	}

	p := &b.packed
	viewSlot := 0
	if s.ClipPlane != [4]float32{} {
		viewSlot = 1
	}
	pass := &p.passes[viewSlot]
	shader := &s.packedMapProgram
	if translucent {
		shader = &s.packedTranslucentMapProgram
	}
	if !shader.tried {
		shader.tried = true
		if err := shader.init(translucent); err != nil {
			log.Printf("initialize packed map renderer: %v", err)
		}
	}
	if shader.program == 0 {
		return false
	}
	b.beginPackedMapUpload()
	if !pass.complete || pass.translucent != translucent || !slices.Equal(pass.draws, b.draws) || !slices.Equal(pass.ids, b.visible) {
		clear(pass.draws)
		pass.draws, pass.ids = pass.draws[:0], pass.ids[:0]
		if !b.preparePacked(pass, translucent, shader.recordLimit) {
			return false
		}
		pass.draws = append(pass.draws, b.draws...)
		pass.ids = append(pass.ids, b.visible...)
		pass.translucent = translucent
	}
	identity := Identity()
	for i := range pass.visible {
		entry := &pass.visible[i]
		record := int(entry.location.record)
		world := &identity
		if entry.key.lightmap == nil {
			world = &b.Transforms[entry.key.placement]
		}
		if world[3] != 0 || world[7] != 0 || world[11] != 0 || world[15] != 1 {
			return false
		}
		p.poses.set(record, world, &entry.key)
	}
	if p.vao == 0 {
		gl.CreateVertexArrays(1, &p.vao)
	}
	buffers := [3]uint32{p.vertices.id, p.indices.id, p.attributes.id}
	if p.bound != buffers {
		bindMeshLayout(p.vao, p.vertices.id, p.indices.id)
		gl.VertexArrayVertexBuffer(p.vao, 1, p.attributes.id, 0, 4)
		gl.VertexArrayAttribIFormat(p.vao, 4, 1, gl.UNSIGNED_INT, 0)
		gl.VertexArrayAttribBinding(p.vao, 4, 1)
		gl.EnableVertexArrayAttrib(p.vao, 4)
		p.bound = buffers
	}

	if !translucent {
		s.blend(false)
	}
	gl.UseProgram(shader.program)
	gl.UniformMatrix4fv(shader.view, 1, false, &s.View[0])
	gl.UniformMatrix4fv(shader.projection, 1, false, &s.projection[0])
	relative := float32(0)
	if s.cameraValid && s.View == s.cameraView {
		relative = 1
	}
	gl.Uniform4f(shader.eye, s.cameraEye[0], s.cameraEye[1], s.cameraEye[2], relative)
	gl.Uniform4fv(shader.clip, 1, &s.ClipPlane[0])
	gl.Uniform3f(shader.light, s.LightDir[0], s.LightDir[1], s.LightDir[2])
	gl.Uniform1f(shader.ambient, s.Ambient)
	gl.Uniform3f(shader.fog, s.FogColor[0], s.FogColor[1], s.FogColor[2])
	gl.Uniform2f(shader.fogRange, s.FogStart, s.FogEnd)
	p.poses.bind(shader.atlasHeight)
	gl.BindVertexArray(p.vao)
	var bound [packedMapTextureCount]*Texture
	gl.FrontFace(gl.CCW)
	gl.Disable(gl.CULL_FACE)
	for i, run := range pass.runs {
		if run.serial.count != 0 {
			gl.UseProgram(s.prog)
			s.worldUniformsValid = false
			if translucent {
				b.drawSerialTranslucentOne(s, run.serial)
			} else if b.packedEquipment {
				d := run.serial
				for _, id := range b.visible[d.first : d.first+d.count] {
					beginModelFaces(true)
					s.drawVisibleModel(d.mesh, d.tex, b.Transforms[id], d.alpha, false, true)
					endModelFaces(true)
				}
			} else {
				b.drawSerial(s, []mapDraw{run.serial})
			}
			gl.UseProgram(shader.program)
			gl.BindVertexArray(p.vao)
			bound = [packedMapTextureCount]*Texture{}
			continue
		}
		var ids [packedMapTextureCount]uint32
		for slot, tex := range run.textures[:run.textureCount] {
			ids[slot] = tex.ID
			if tex != bound[slot] {
				gl.BindTextureUnit(uint32(slot), tex.ID)
				bound[slot] = tex
			}
		}
		gl.Uniform1uiv(shader.imageIDs, int32(run.textureCount), &ids[0])
		gl.Uniform1i(shader.imageCount, int32(run.textureCount))
		end := len(pass.counts)
		if i+1 < len(pass.runs) {
			end = pass.runs[i+1].start
		}
		gl.MultiDrawElementsBaseVertexWithOffsets(gl.TRIANGLES, &pass.counts[run.start], run.kind, &pass.offsets[run.start], int32(end-run.start), &pass.bases[run.start])
		drawCalls++
	}
	gl.UseProgram(s.prog)
	s.worldUniformsValid = false
	return true
}

func (b *MapBatch) preparePacked(pass *packedMapPass, translucent bool, maxRecords int) bool {
	p := &b.packed
	pass.counts, pass.bases, pass.offsets, pass.runs = pass.counts[:0], pass.bases[:0], pass.offsets[:0], pass.runs[:0]
	if p.locations == nil {
		p.locations = make(map[packedMapMaterial]map[uint32]packedMapLocation)
	}
	pass.complete = true
	for _, draw := range b.draws {
		material := packedMapMaterial{draw.mesh, draw.tex, draw.lightmap, draw.unlit, !translucent && draw.lightmap == nil && (draw.mesh.CullBack || b.packedEquipment), draw.alpha}
		locations := p.locations[material]
		if locations == nil {
			locations = make(map[uint32]packedMapLocation)
			p.locations[material] = locations
		}
		kind := draw.mesh.indexType
		texture := diffuseTexture(draw.tex)
		for i := draw.first; i < draw.first+draw.count; i++ {
			key := packedMapKey{material, b.visible[i]}
			loc, ok := pass.location(p, len(pass.counts), key, locations, maxRecords)
			if !ok {
				pass.complete = false
				// Keep available geometry batched either side of a cold range.
				if len(pass.runs) != 0 {
					last := &pass.runs[len(pass.runs)-1].serial
					if last.count != 0 && last.first+last.count == i && last.mesh == draw.mesh &&
						last.tex == draw.tex && last.lightmap == draw.lightmap && last.unlit == draw.unlit && last.alpha == draw.alpha {
						last.count++
						continue
					}
				}
				d := draw
				d.first, d.count = i, 1
				pass.runs = append(pass.runs, packedMapRun{start: len(pass.counts), serial: d})
				continue
			}
			if len(pass.runs) == 0 || pass.runs[len(pass.runs)-1].serial.count != 0 ||
				pass.runs[len(pass.runs)-1].kind != kind {
				pass.runs = append(pass.runs, packedMapRun{start: len(pass.counts), kind: kind})
			}
			run := &pass.runs[len(pass.runs)-1]
			oldCount := run.textureCount
			_, dOK := run.texture(texture)
			_, lOK := run.texture(draw.lightmap)
			if !dOK || !lOK {
				run.textureCount = oldCount
				pass.runs = append(pass.runs, packedMapRun{start: len(pass.counts), kind: kind})
				run = &pass.runs[len(pass.runs)-1]
				run.texture(texture)
				run.texture(draw.lightmap)
			}
			pass.counts = append(pass.counts, draw.mesh.Count)
			pass.bases = append(pass.bases, loc.vertex)
			pass.offsets = append(pass.offsets, loc.index)
		}
	}
	clear(pass.visible[len(pass.counts):])
	pass.visible = pass.visible[:len(pass.counts)]
	return len(pass.counts) != 0
}

func (p *packedMap) trim() {
	dead := 0
	for mesh := range p.indexOffsets {
		if mesh.vbo == 0 {
			dead++
		}
	}
	if dead != 0 && (dead*4 >= len(p.indexOffsets) || p.vertices.used > p.vertexLimit*3/4) {
		p.close()
	}
}

func (p *packedMap) close() {
	if p.vao != 0 {
		gl.DeleteVertexArrays(1, &p.vao)
	}
	p.poses.close()
	p.vertices.close()
	p.indices.close()
	p.attributes.close()
	*p = packedMap{}
}
