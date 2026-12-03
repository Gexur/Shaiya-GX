// Package scene builds drawable worlds from the original data: field
// terrain with its layer masks and lightmap, dungeon geometry and the WLD
// object instances. Rendering rules follow docs/apariencia.md.
package scene

import (
	"fmt"
	"math/rand/v2"
	"path"
	"sort"
	"strings"
	"time"
	"weak"

	"github.com/Spelunkern/Shaiya-GX/internal/clientlog"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/data/effect"
	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/data/model"
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// Assets caches GPU textures and models loaded from the archive.
type Assets struct {
	preparedRemote     *PreparedRemoteAppearance
	actionTables       map[actionTableKey][]model.Action
	UploadInterface    func(img.Texture) (*render.Texture, error)
	GroundGeometryOnly bool
	characterMLT       map[string]*model.MLT
	// ClothGround returns the terrain height under an actor for the EP5.4
	// cape ground clamp (0x410580); nil or false falls back to the actor.
	ClothGround func(x, z float32) (float32, bool)
	// ClothPasses is how many times the client draws an actor per frame. The
	// EP5.4 cape steps inside the actor draw (0x414fb0), so with the water
	// option on a map with water (pass 0x5403b0) it advances twice per frame,
	// each with the full frame time. 0 means 1.
	ClothPasses          int
	monsterEffectLibrary *effect.Library
	monsterEffectTried   bool
	cloaks               map[string]*cloakGeometry
	cloakSources         map[string]*CloakSource
	emblems              *emblemTables
	emblemMesh           *render.Mesh
	Arc                  *archive.Archive
	textures             map[string]*render.Texture
	models               map[string]*Model
	parts                map[string]*skinPart
	portableSkin         map[string]*skinPart
	clips                map[string]*Clip
	clipPaths            map[string]clipResult // exact request, including missing files
	Missing              map[string]bool
	byStem               map[string]string
	monsters             []sdata.Monster
	creatures            []model.Creature
	npcVisuals           []model.Creature
	vehicles             [4][]model.Creature
	itemTables           map[string]*model.ITM
	itemParts            map[string]*Part
	groundModels         [4]*GroundModel
	groundAttempted      [4]bool
	effectTemplates      map[string]*effectTemplate
	effectMeshes         map[string]*effectGeometry
	effectOrder          []string
	mapEffectFile        string
	mapEffectLibrary     *effect.Library
	gpuEffects           render.EffectGeometryCache
	effectTexture        func(file string, world bool) *render.Texture
	effectQuad           *render.Mesh
	effectMirrorQuad     *render.Mesh
	weaponSEFF           *effect.SEFF
	weaponSEFFTried      bool
	weaponRecipes        map[int32]*weaponEnchantRecipe
	weaponQuad           *render.Mesh
	itemGlowLibraries    [4]*effect.Library
	itemGlowTried        [4]bool
	liveActors           []weak.Pointer[Character]
	actorRetirement      []actorResource
	openWorlds           map[*World]bool
	alternate            *alternateAssetDevice
	vulkan               *assetDevice
	meshPool             *vulkan.MeshBufferPool
	effectSeed           *rand.PCG
}

func NewAssets(a *archive.Archive) *Assets {
	return &Assets{Arc: a, textures: map[string]*render.Texture{}, models: map[string]*Model{}, parts: map[string]*skinPart{}, clips: map[string]*Clip{}, clipPaths: map[string]clipResult{}, Missing: map[string]bool{}}
}

type alternateAssetDevice struct {
	skin         func([]render.SkinVertex, []uint32) (*render.SkinMesh, error)
	mesh         func([]render.Vertex, []uint32) (*render.Mesh, error)
	texture      func(img.Texture, img.Texture, bool) (*render.Texture, error)
	terrainMesh  func([]render.Vertex, []uint32) (*render.Mesh, error)
	prepareWorld func(img.Texture) (img.Texture, error)
	err          error
}

func (d *alternateAssetDevice) uploadTexture(source, pixels img.Texture, world bool) *render.Texture {
	texture, err := d.texture(source, pixels, world)
	if err != nil && d.err == nil {
		d.err = err
	}
	return texture
}

type assetDevice struct {
	device *vulkan.Device
	mips   img.MipReference
	err    error
}

func NewVulkanAssets(arc *archive.Archive, device *vulkan.Device, mips img.MipReference) *Assets {
	assets := NewAssets(arc)
	assets.vulkan = &assetDevice{device: device, mips: mips}
	return assets
}

func (s *Assets) fork() *Assets {
	assets := NewAssets(s.Arc)
	assets.alternate = s.alternate
	assets.vulkan = s.vulkan
	assets.effectSeed = s.effectSeed
	return assets
}

// SeedPreviewEffects fixes per-emitter randomness for offline captures.
func (s *Assets) SeedPreviewEffects(seed uint64) {
	s.effectSeed = rand.NewPCG(seed, seed^0x47d7b81dbab6bafe)
}

func (s *Assets) RenderError() error {
	if s.alternate != nil {
		return s.alternate.err
	}
	if s.vulkan == nil {
		return nil
	}
	return s.vulkan.err
}

func (s *Assets) newMesh(vertices []render.Vertex, indices []uint32) *render.Mesh {
	return s.uploadMesh(vertices, indices, false)
}

func (s *Assets) uploadMesh(vertices []render.Vertex, indices []uint32, terrain bool) *render.Mesh {
	if s.alternate != nil {
		upload := s.alternate.mesh
		if terrain {
			upload = s.alternate.terrainMesh
		}
		mesh, err := upload(vertices, indices)
		if err != nil {
			if s.alternate.err == nil {
				s.alternate.err = err
			}
			return &render.Mesh{}
		}
		return mesh
	}
	if s.vulkan == nil {
		return render.NewMesh(vertices, indices)
	}
	var mesh *render.Mesh
	var err error
	if s.meshPool != nil {
		mesh, err = render.NewPooledVulkanMesh(s.meshPool, vertices, indices)
	} else {
		mesh, err = render.NewVulkanMesh(s.vulkan.device, vertices, indices)
	}
	if err == nil {
		return mesh
	}
	if s.vulkan.err == nil {
		s.vulkan.err = err
	}
	return &render.Mesh{}
}

func (s *Assets) newPosedMesh(vertices []render.Vertex, indices []uint32) *render.Mesh {
	if s.alternate != nil || s.vulkan != nil {
		return s.newMesh(vertices, indices)
	}
	mesh := render.NewAnimatedMesh(len(vertices), indices)
	mesh.UpdateVertices(vertices)
	return mesh
}

func (s *Assets) updatePoseMesh(mesh *render.Mesh, vertices []render.Vertex, indices []uint32) {
	if s.alternate != nil {
		replacement, err := s.alternate.mesh(vertices, indices)
		if err != nil {
			if s.alternate.err == nil {
				s.alternate.err = err
			}
			return
		}
		replacement.CullBack = mesh.CullBack
		mesh.Delete()
		*mesh = *replacement
		return
	}
	if s.vulkan == nil {
		mesh.UpdateVertices(vertices)
		return
	}
	if err := mesh.UpdateVulkanVertices(vertices, indices); err != nil && s.vulkan.err == nil {
		s.vulkan.err = err
	}
}

func (g *assetDevice) prepareWorldTexture(source img.Texture) (img.Texture, error) {
	chain, err := g.mips.Complete(source)
	if err != nil && g.mips != "" {
		clientlog.Warnf("world mip reference: %v", err)
		return img.CompleteMipChain(source)
	}
	return chain, err
}

func (s *Assets) uploadTexture(source img.Texture, world bool) *render.Texture {
	if d := s.alternate; d != nil {
		pixels := source
		if world {
			var err error
			pixels, err = d.prepareWorld(source)
			if err != nil {
				if d.err == nil {
					d.err = err
				}
				return nil
			}
		}
		return d.uploadTexture(source, pixels, world)
	}
	if s.vulkan == nil {
		if world {
			return render.UploadWorld(source)
		}
		return render.Upload(source)
	}
	var texture *render.Texture
	var err error
	if world {
		var chain img.Texture
		chain, err = s.vulkan.prepareWorldTexture(source)
		if err == nil {
			texture, err = render.UploadVulkanWorld(s.vulkan.device, source, chain)
		}
	} else {
		texture, err = render.UploadVulkanSprite(s.vulkan.device, source)
	}
	if err != nil && s.vulkan.err == nil {
		s.vulkan.err = err
	}
	return texture
}

// DDSName applies the data's convention: models and worlds name their
// textures ".tga" but the files are ".dds".
func DDSName(name string) string {
	name = strings.ReplaceAll(name, `\`, "/")
	if ext := path.Ext(name); ext != "" {
		name = strings.TrimSuffix(name, ext)
	}
	return name + ".dds"
}

// Texture loads dir/name once; a missing texture is remembered and nil.
func (s *Assets) Texture(file string) *render.Texture { return s.texture(file, false) }

func (s *Assets) worldTexture(file string) *render.Texture { return s.texture(file, true) }

func (s *Assets) texture(file string, world bool) *render.Texture {
	key := strings.ToLower(file)
	if world {
		key = "world:" + key
	}
	if t, ok := s.textures[key]; ok {
		return t
	}
	var tex *render.Texture
	if decoded := s.readTexture(file); decoded.err == nil {
		tex = s.uploadTexture(decoded.texture, world)
	}
	if tex == nil {
		s.Missing[file] = true
	}
	s.textures[key] = tex
	return tex
}

type decodedTexture struct {
	texture img.Texture
	err     error
}

func (s *Assets) readTexture(file string) decodedTexture {
	if p := s.preparedRemote; p != nil {
		if decoded, ok := p.textures[file]; ok {
			return decoded
		}
	}
	b, err := s.Arc.ReadFile(file)
	if err != nil {
		return decodedTexture{err: err}
	}
	texture, err := img.DecodeResource(file, b)
	return decodedTexture{texture, err}
}

// Model albedo uses WRAP, as Phoenix account_ep5.gdshader and its native
// material adapter. SMOD/3DC UVs intentionally extend beyond the unit square;
// CLAMP stretches the last texel over whole roofs, walls and model surfaces.
// UI atlases, terrain masks and lightmaps retain Texture's clamp addressing.
func (s *Assets) modelTexture(file string) *render.Texture {
	key := "model:" + strings.ToLower(file)
	if t, ok := s.textures[key]; ok {
		return t
	}
	var tex *render.Texture
	if decoded := s.readTexture(file); decoded.err == nil {
		// Game.exe 0x53dbd0 asks D3DX for a full chain (MipLevels -1) and the
		// model sampler blends levels (MIPFILTER LINEAR). Authored levels are
		// kept; without the missing ones, distant cutouts turn to grain.
		source := decoded.texture
		if chain, err := img.CompleteMipChain(source); err == nil {
			source = chain
		}
		tex = s.uploadTexture(source, false)
	}
	if tex == nil {
		s.Missing[file] = true
	} else {
		tex.SetWrap(true)
	}
	s.textures[key] = tex
	return tex
}

// Part is one textured mesh of a model.
type Part struct {
	lods     []staticMeshLOD
	Mesh     *render.Mesh
	Tex      *render.Texture
	Alpha    bool
	boundMin render.V3
	boundMax render.V3
	bounded  bool
}

type Model struct {
	occluders          [][3]render.V3
	lodErrors          [2]float32
	lodAvailable       [2]bool
	colliders          []world.CollisionMesh
	hidden             *HiddenBox // editor form of the colliders
	center             render.V3
	radius             float32
	Parts              []Part
	BoundMin, BoundMax render.V3
}

// SMOD loads a static model; textures come from Entity/Texture.
func (s *Assets) SMOD(file string) (*Model, error) {
	key := strings.ToLower(file)
	if m, ok := s.models[key]; ok {
		return m, nil
	}
	b, err := s.Arc.ReadFile(file)
	if err != nil {
		return nil, err
	}
	sm, err := world.ParseSMOD(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return s.uploadSMOD(key, sm, nil, nil)
}

// StaticMeshGeometry prepares decoded SMOD geometry for upload to a graphics device.
func StaticMeshGeometry(mesh world.SMODMesh) ([]render.Vertex, []uint32) {
	vertices := make([]render.Vertex, len(mesh.Vertices))
	for i, v := range mesh.Vertices {
		vertices[i] = render.Vertex{Pos: render.V3(v.Pos), Normal: render.V3(v.Normal), UV: v.UV}
	}
	indices := make([]uint32, 0, len(mesh.Faces)*3)
	for _, f := range mesh.Faces {
		if int(f[0]) < len(vertices) && int(f[1]) < len(vertices) && int(f[2]) < len(vertices) {
			indices = append(indices, uint32(f[0]), uint32(f[1]), uint32(f[2]))
		}
	}
	return vertices, indices
}

func (s *Assets) uploadSMOD(key string, sm *world.SMOD, preparedLODs [][]staticLODCPU, cullBack []bool) (*Model, error) {
	if cullBack == nil {
		sm, cullBack = PrepareStaticSurfaces(sm)
	}
	upload := newSMODUpload(key, sm, preparedLODs, cullBack)
	upload.advance(s, time.Time{})
	return upload.model, nil
}

type smodUpload struct {
	key       string
	parsed    *world.SMOD
	lods      [][]staticLODCPU
	cullBack  []bool
	model     *Model
	lo, hi    render.V3
	hasBounds bool
	next      int
}

func newSMODUpload(key string, sm *world.SMOD, lods [][]staticLODCPU, cullBack []bool) *smodUpload {
	return &smodUpload{key: strings.ToLower(key), parsed: sm, lods: lods, cullBack: cullBack, model: &Model{colliders: sm.Colliders}}
}

// Publish a model only after its parts, bounds and occluders are complete.
func (u *smodUpload) advance(s *Assets, deadline time.Time) bool {
	m, key := u.model, u.key
	foliage := strings.HasPrefix(key, "entity/grass/") || strings.HasPrefix(key, "entity/tree/")
	for ; u.next < len(u.parsed.Meshes); u.next++ {
		if !deadline.IsZero() && !time.Now().Before(deadline) {
			return false
		}
		meshIndex, mesh := u.next, u.parsed.Meshes[u.next]
		v, idx := StaticMeshGeometry(mesh)
		for _, vertex := range v {
			point := vertex.Pos
			if !u.hasBounds {
				u.lo, u.hi, u.hasBounds = point, point, true
			}
			for axis := range 3 {
				u.lo[axis] = min(u.lo[axis], point[axis])
				u.hi[axis] = max(u.hi[axis], point[axis])
			}
		}
		p := Part{Mesh: s.newMesh(v, idx)}
		// WLD Objects is the native Ladder section: thin sheets must remain
		// visible from either side, matching Phoenix. No solid collision is added.
		p.Mesh.CullBack = u.cullBack[meshIndex] && !strings.HasPrefix(key, "entity/object/")
		if mesh.Texture != "" {
			p.Tex = s.worldTexture("Entity/Texture/" + DDSName(path.Base(strings.ReplaceAll(mesh.Texture, `\`, "/"))))
			p.Alpha = p.Tex != nil
			if p.Tex != nil {
				p.Tex.SetWrap(true)
				if foliage && !p.Tex.Opaque {
					p.Tex.BlendMipLevels()
				}
			}
		}
		if meshIndex < len(u.lods) {
			p.lods = make([]staticMeshLOD, 2)
			for level, lod := range u.lods[meshIndex] {
				if len(lod.indices) == 0 {
					continue
				}
				p.lods[level] = staticMeshLOD{mesh: s.newMesh(lod.vertices, lod.indices), error: lod.error}
				p.lods[level].mesh.CullBack = p.Mesh.CullBack
				m.lodAvailable[level] = true
				m.lodErrors[level] = max(m.lodErrors[level], lod.error)
			}
		}
		if p.Tex == nil || p.Tex.Opaque {
			for i := 0; i < len(idx); i += 3 {
				tri := [3]render.V3{v[idx[i]].Pos, v[idx[i+1]].Pos, v[idx[i+2]].Pos}
				if triangleArea2(tri) >= minOccluderArea {
					m.occluders = append(m.occluders, tri)
				}
			}
		}
		m.Parts = append(m.Parts, p)
	}
	sort.Slice(m.occluders, func(i, j int) bool { return triangleArea2(m.occluders[i]) > triangleArea2(m.occluders[j]) })
	if len(m.occluders) > maxModelOccluders {
		m.occluders = append([][3]render.V3(nil), m.occluders[:maxModelOccluders]...)
	}
	m.BoundMin, m.BoundMax = u.lo, u.hi
	m.center = u.lo.Add(u.hi).Scale(.5)
	m.radius = u.hi.Sub(u.lo).Len() * .5
	s.models[key] = m
	return true
}

// optionalTexture loads a texture that may legitimately be absent (field
// masks exist only for the layers a section uses); absence is not logged.
func (s *Assets) optionalTexture(file string) *render.Texture {
	if _, ok := s.Arc.Lookup(file); !ok {
		return nil
	}
	return s.worldTexture(file)
}

// LoadMap loads world/<id>.wld as a field or a dungeon.
func LoadMap(a *Assets, id uint16) (*World, error) {
	file := fmt.Sprintf("world/%d.wld", id)
	b, err := a.Arc.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var loaded *World
	if len(b) >= 3 && string(b[:3]) == "DUN" {
		loaded, err = LoadDungeon(a, file)
	} else {
		loaded, err = loadStreamedField(a, fmt.Sprint(id))
	}
	if err != nil {
		return nil, err
	}
	if err = loaded.prepareCollisions(a); err != nil {
		loaded.Close()
		return nil, fmt.Errorf("map %d collision data: %w", id, err)
	}
	return loaded, nil
}

// CacheSizes reports the entries held by the shared asset caches.
func (s *Assets) CacheSizes() map[string]int {
	return map[string]int{"textures": len(s.textures), "models": len(s.models), "parts": len(s.parts), "clips": len(s.clips),
		"itemParts": len(s.itemParts), "cloaks": len(s.cloaks), "effectTemplates": len(s.effectTemplates), "effectMeshes": len(s.effectMeshes),
		"actors": len(s.liveActors)}
}
