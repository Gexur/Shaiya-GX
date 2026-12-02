package scene

import (
	"path"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/data/model"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type preparedRemoteSkin struct {
	part    *skinPart
	indices []uint32
	err     error
}

type preparedRemoteItem struct {
	vertices []render.Vertex
	indices  []uint32
	err      error
}

// PreparedRemoteAppearance contains CPU data only. graphics objects are created
// from it on the render thread.
type PreparedRemoteAppearance struct {
	appearance Appearance
	files      []CharacterPartFile
	skins      map[string]preparedRemoteSkin
	items      map[string]preparedRemoteItem
	textures   map[string]decodedTexture
	tables     map[string]*model.ITM
	cloak      *CloakSource
	idleFile   string
	idleClip   *Clip
	missing    map[string]bool
}

type remoteAssetRequest struct {
	id         uint32
	appearance Appearance
}

type remoteAssetResult struct {
	remoteAssetRequest
	data *PreparedRemoteAppearance
}

// RemoteAssetLoader owns the bounded queue for newly visible player models.
// The workers never access the main Assets cache or create graphics objects.
type RemoteAssetLoader struct {
	arc     *archive.Archive
	warming bool
	stop    chan struct{}
	jobs    chan remoteAssetRequest
	results chan remoteAssetResult
	pending map[uint32]struct{}
	ready   map[uint32]remoteAssetResult
}

const remoteAssetQueueSize = 16

func NewRemoteAssetLoader(arc *archive.Archive) *RemoteAssetLoader {
	l := &RemoteAssetLoader{
		arc:     arc,
		stop:    make(chan struct{}),
		jobs:    make(chan remoteAssetRequest, remoteAssetQueueSize),
		results: make(chan remoteAssetResult, remoteAssetQueueSize),
		pending: make(map[uint32]struct{}),
		ready:   make(map[uint32]remoteAssetResult),
	}
	for range 2 {
		go l.load(arc)
	}
	return l
}

func (l *RemoteAssetLoader) Close() {
	if l != nil {
		close(l.stop)
	}
}

func (l *RemoteAssetLoader) Poll(wanted func(uint32) bool) {
	for id := range l.ready {
		if !wanted(id) {
			delete(l.ready, id)
		}
	}
	for {
		select {
		case result := <-l.results:
			delete(l.pending, result.id)
			if wanted(result.id) {
				l.ready[result.id] = result
			}
		default:
			return
		}
	}
}

func (l *RemoteAssetLoader) CanRequest(id uint32) bool {
	if _, ok := l.ready[id]; ok {
		return true
	}
	_, pending := l.pending[id]
	return !pending && len(l.pending)+len(l.ready) < remoteAssetQueueSize
}

func (l *RemoteAssetLoader) Request(id uint32, appearance Appearance, admit bool) *PreparedRemoteAppearance {
	if result, ok := l.ready[id]; ok {
		if result.appearance == appearance {
			if !admit {
				return nil
			}
			delete(l.ready, id)
			return result.data
		}
		delete(l.ready, id)
	}
	if _, exists := l.pending[id]; !exists && len(l.pending)+len(l.ready) < remoteAssetQueueSize {
		l.jobs <- remoteAssetRequest{id, appearance}
		l.pending[id] = struct{}{}
	}
	return nil
}

func (l *RemoteAssetLoader) load(arc *archive.Archive) {
	assets := NewAssets(arc)
	for {
		select {
		case <-l.stop:
			return
		case req := <-l.jobs:
			result := remoteAssetResult{req, assets.prepareRemoteAppearance(req.appearance)}
			select {
			case l.results <- result:
			case <-l.stop:
				return
			}
		}
	}
}

// WarmCrowdAnimations prefetches action files when a substantial crowd
// appears. The same world can reuse this work across later visibility changes.
func (l *RemoteAssetLoader) WarmCrowdAnimations() {
	if !l.warming {
		l.warming = true
		go l.warmAnimations(l.arc)
	}
}

func (l *RemoteAssetLoader) warmAnimations(arc *archive.Archive) {
	// Read ANI files ahead of combat to warm the OS cache. Playback keeps
	// its normal timing and the render thread owns the parsed clip cache.
	for _, folder := range raceFolders {
		dir, ok := arc.LookupDir("Character/" + folder + "/ANI")
		if !ok {
			continue
		}
		for _, file := range dir.Files {
			select {
			case <-l.stop:
				return
			default:
			}
			if strings.EqualFold(path.Ext(file.Name), ".ani") {
				arc.WarmFile(file)
			}
		}
	}
}

func (s *Assets) prepareRemoteAppearance(a Appearance) *PreparedRemoteAppearance {
	s.Missing = make(map[string]bool)
	p := &PreparedRemoteAppearance{
		appearance: a,
		files:      s.CharacterPartFiles(a),
		skins:      make(map[string]preparedRemoteSkin),
		items:      make(map[string]preparedRemoteItem),
		textures:   make(map[string]decodedTexture),
		tables:     make(map[string]*model.ITM),
	}
	pose := newCharacter(s, a)
	pose.SetClip("000_normal")
	p.idleFile, p.idleClip = pose.clipFile, pose.clip
	for _, file := range p.files {
		p.prepareSkin(s, file.Mesh)
		p.prepareTexture(s, file.Texture)
	}
	for _, item := range [2][2]uint8{{a.WeaponType, a.WeaponModel}, {a.ShieldType, a.ShieldModel}} {
		if item[0] == 0 {
			continue
		}
		mesh, texture, table, _, err := s.itemRecord(item[0], item[1])
		if err == nil {
			p.tables[s.itemTablePath(item[0])] = table
			vertices, indices, err := s.readItemGeometry(mesh)
			p.items[mesh] = preparedRemoteItem{vertices, indices, err}
			p.prepareTexture(s, texture)
		}
	}
	if a.CloakType == 24 || a.CloakType == 39 {
		if src, err := s.CloakSource(a); err == nil {
			p.cloak = src
			p.prepareSkin(s, src.Shoulder)
			p.prepareTexture(s, src.Texture)
		}
	}
	p.missing = s.Missing
	return p
}

func (p *PreparedRemoteAppearance) prepareSkin(s *Assets, file string) {
	part, indices, err := s.readSkinFile(file)
	p.skins[file] = preparedRemoteSkin{part, indices, err}
}

func (p *PreparedRemoteAppearance) prepareTexture(s *Assets, file string) {
	if _, exists := p.textures[file]; file != "" && !exists {
		p.textures[file] = s.readTexture(file)
	}
}

// BuildPreparedRemote installs only this appearance's CPU data while assembling
// the actor. The ordinary live asset cache still owns the GPU resources.
func (s *Assets) BuildPreparedRemote(p *PreparedRemoteAppearance, clip string) (*Character, error) {
	for file := range p.missing {
		s.Missing[file] = true
	}
	if s.itemTables == nil {
		s.itemTables = make(map[string]*model.ITM)
		s.itemParts = make(map[string]*Part)
	}
	for key, table := range p.tables {
		if s.itemTables[key] == nil {
			s.itemTables[key] = table
		}
	}
	if p.cloak != nil {
		_, key := cloakSourcePath(p.appearance)
		if s.cloakSources == nil {
			s.cloakSources = make(map[string]*CloakSource)
		}
		if s.cloakSources[key] == nil {
			s.cloakSources[key] = p.cloak
		}
	}
	if p.idleClip != nil && s.clips["ani:"+strings.ToLower(p.idleFile)] == nil {
		s.clips["ani:"+strings.ToLower(p.idleFile)] = p.idleClip
		s.clipPaths[p.idleFile] = clipResult{clip: p.idleClip}
	}
	s.preparedRemote = p
	defer func() { s.preparedRemote = nil }()
	return buildCharacter(s, p.appearance, clip, p.files)
}
