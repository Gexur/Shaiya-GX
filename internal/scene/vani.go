package scene

import (
	"fmt"
	"iter"
	"math"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type vaniPart struct {
	mesh        *render.Mesh
	frameMeshes []*render.Mesh
	texture     *render.Texture
	frames      [][]world.Vertex
	vertices    []render.Vertex
}

func loadVani(a *Assets, file string) (*vaniAsset, error) {
	data, err := a.Arc.ReadFile(file)
	if err != nil {
		return nil, err
	}
	parsed, err := world.ParseVANI(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return uploadVani(a, file, parsed)
}
func uploadVani(a *Assets, file string, parsed *world.VANI) (*vaniAsset, error) {
	upload := newVANIUpload(file, parsed)
	upload.advance(a, time.Time{})
	return upload.asset, nil
}

type vaniUpload struct {
	asset      *vaniAsset
	parsed     *world.VANI
	part, next int
	indices    []uint32
	vertices   []render.Vertex
}

func newVANIUpload(file string, parsed *world.VANI) *vaniUpload {
	asset := &vaniAsset{frame: -1, count: parsed.FrameCount, frameMilliseconds: parsed.FrameMilliseconds, center: render.V3(parsed.Center), radius: parsed.Radius}
	asset.unlit = strings.EqualFold(path.Base(file), "Login_effect_water01a.VANI")
	asset.parts = make([]vaniPart, len(parsed.Meshes))
	return &vaniUpload{asset: asset, parsed: parsed}
}

// Upload a few complete animation meshes at a time. Publish the asset only
// after every pose is ready, so elapsed-time sampling never sees a partial VANI.
func (u *vaniUpload) advance(a *Assets, deadline time.Time) bool {
	for uploaded := 0; u.part < len(u.parsed.Meshes); {
		if !deadline.IsZero() && (uploaded >= 4 || !time.Now().Before(deadline)) {
			return false
		}
		src := u.parsed.Meshes[u.part]
		part := &u.asset.parts[u.part]
		if u.next == 0 {
			part.texture = a.FindTexture(src.Texture)
			if part.texture != nil {
				part.texture.SetWrap(true)
			}
			part.frameMeshes = make([]*render.Mesh, len(src.Frames))
			u.indices = u.indices[:0]
			for _, face := range src.Faces {
				u.indices = append(u.indices, uint32(face[0]), uint32(face[1]), uint32(face[2]))
			}
		}
		if u.next < len(src.Frames) {
			frame := src.Frames[u.next]
			u.vertices = slices.Grow(u.vertices[:0], len(frame))[:len(frame)]
			FillVANIVertices(u.vertices, frame)
			part.frameMeshes[u.next] = a.newMesh(u.vertices, u.indices)
			part.mesh = part.frameMeshes[0]
			u.next++
			uploaded++
		}
		if u.next == len(src.Frames) {
			u.part++
			u.next = 0
		}
	}
	return true
}

type vaniAsset struct {
	visibleWorlds     []render.M4
	parts             []vaniPart
	frameMilliseconds int32
	unlit             bool
	worlds            []render.M4
	frame             int
	count             int
	center            render.V3
	radius            float32
}

func (v *vaniAsset) draw(s *render.Scene3D, elapsed float64) {
	if len(v.worlds) == 0 || v.count == 0 {
		return
	}
	v.updatePose(elapsed)
	alpha := render.NativeWorldAlphaRef(false)
	if len(v.worlds) == 1 {
		for _, part := range v.parts {
			s.DrawWorldModel(part.mesh, part.texture, v.worlds[0], alpha)
		}
		return
	}
	s.SetInstances(v.worlds)
	for _, part := range v.parts {
		s.DrawWorldInstanced(part.mesh, part.texture, alpha)
	}
}

func (v *vaniAsset) updatePose(elapsed float64) {
	frame := v.frameAt(elapsed)
	if frame != v.frame {
		for i := range v.parts {
			p := &v.parts[i]
			if frame < len(p.frameMeshes) {
				p.mesh = p.frameMeshes[frame]
				continue
			}
			if frame < len(p.frames) {
				for j, src := range p.frames[frame] {
					p.vertices[j] = render.Vertex{Pos: render.V3(src.Pos), Normal: render.V3(src.Normal), UV: src.UV}
				}
				p.mesh.UpdateVertices(p.vertices)
			}
		}
		v.frame = frame
	}
}

func (v *vaniAsset) close() { v.releaseMeshes(func(mesh *render.Mesh) { mesh.Delete() }) }

func (v *vaniAsset) releaseMeshes(release func(*render.Mesh)) {
	for i := range v.parts {
		p := &v.parts[i]
		if len(p.frameMeshes) > 0 {
			for _, m := range p.frameMeshes {
				if m != nil {
					release(m)
				}
			}
			p.frameMeshes = nil
			p.mesh = nil
		} else {
			if p.mesh != nil {
				release(p.mesh)
			}
		}
	}
}

type vaniPlacement struct {
	asset  *vaniAsset
	matrix render.M4
	depth  float32
}

type VANIPlacement struct {
	File    string
	Matrix  render.M4
	Blended bool
}

// VANIPlacements visits the opaque and transparent WLD placement groups.
func VANIPlacements(w *world.WLD) iter.Seq[VANIPlacement] {
	return func(yield func(VANIPlacement) bool) {
		for i, group := range []world.Group{w.VaniA, w.VaniB} {
			for _, inst := range group.Instances {
				if inst.Asset < 0 || int(inst.Asset) >= len(group.Assets) {
					continue
				}
				name := path.Base(strings.ReplaceAll(group.Assets[inst.Asset], `\`, "/"))
				matrix := render.Basis(render.V3(inst.Pos), render.V3(inst.Fwd), render.V3(inst.Up))
				if !yield(VANIPlacement{File: "Entity/VAni/" + name, Matrix: matrix, Blended: i != 0}) {
					return
				}
			}
		}
	}
}

func (w *World) addVanis(a *Assets) {
	assets := make(map[string]*vaniAsset)
	for p := range VANIPlacements(w.WLD) {
		key := strings.ToLower(p.File)
		asset, exists := assets[key]
		if !exists {
			asset, _ = loadVani(a, p.File)
			if asset != nil {
				w.vanis = append(w.vanis, asset)
			}
			assets[key] = asset
		}
		if asset == nil {
			continue
		}
		if p.Blended {
			w.blendedVani = append(w.blendedVani, vaniPlacement{asset: asset, matrix: p.Matrix})
		} else {
			asset.worlds = append(asset.worlds, p.Matrix)
		}
	}
}

// visibleVANI is one placement of the sorted translucent pass: a VANI-B asset
// or a WLD Grass model (Game.exe 0x44a6xx draws both lists together).
type visibleVANI struct {
	asset     *vaniAsset
	model     *Model
	lod       int
	placement uint32
	depth     float32
}

func (w *World) queueBlendedVani(s *render.Scene3D, asset *vaniAsset, matrix render.M4, center render.V3) {
	batch := &w.vaniBatch
	placement := uint32(len(batch.Transforms))
	batch.Transforms = append(batch.Transforms, matrix)
	w.queueIndexedVANI(s, asset, placement, center)
}

func (w *World) queueIndexedVANI(s *render.Scene3D, asset *vaniAsset, placement uint32, center render.V3) {
	depth := center[0]*s.View[2] + center[1]*s.View[6] + center[2]*s.View[10]
	w.visibleBlendedVani = append(w.visibleBlendedVani, visibleVANI{asset: asset, placement: placement, depth: depth})
}

// queueBlendedModelAt places a WLD Grass model outside the resident batch.
func (w *World) queueBlendedModelAt(s *render.Scene3D, model *Model, matrix render.M4, center render.V3) {
	batch := &w.vaniBatch
	placement := uint32(len(batch.Transforms))
	batch.Transforms = append(batch.Transforms, matrix)
	w.queueBlendedModel(s, model, 0, placement, center)
}

// queueBlendedModel adds a WLD Grass placement to the translucent pass.
func (w *World) queueBlendedModel(s *render.Scene3D, model *Model, lod int, placement uint32, center render.V3) {
	depth := center[0]*s.View[2] + center[1]*s.View[6] + center[2]*s.View[10]
	w.visibleBlendedVani = append(w.visibleBlendedVani, visibleVANI{model: model, lod: lod, placement: placement, depth: depth})
}

func (w *World) clearBlendedVANI() {
	clear(w.visibleBlendedVani)
	w.visibleBlendedVani = w.visibleBlendedVani[:0]
	if len(w.vaniBatch.Transforms) > w.vaniResidentCount {
		w.vaniBatch.Transforms = w.vaniBatch.Transforms[:w.vaniResidentCount]
	}
}

// Order floats back-to-front and retain submission order for ties.
// Canonicalize signed zero and place NaNs last, like cmp.Compare.
func vaniDepthKey(depth float32, index uint32) uint64 {
	bits := math.Float32bits(depth)
	if depth == 0 {
		bits = 0
	}
	if math.IsNaN(float64(depth)) {
		return uint64(0xffffffff)<<32 | uint64(index)
	}
	if bits>>31 == 0 {
		bits ^= 0x80000000
	} else {
		bits = ^bits
	}
	return uint64(^bits)<<32 | uint64(index)
}

// DrawTranslucentVANI runs after opaque geometry and actors so that transparent
// texels reveal the correct surface. All visible placements are sorted strictly
// back-to-front and submitted through vaniBatch so mixed foliage assets share
// indirect draw calls without changing compositing order.
func (w *World) DrawTranslucentVANI(s *render.Scene3D) {
	if s.Shadow {
		return
	}
	if w.stream != nil && s.ClipPlane == [4]float32{} {
		if s.UsesVulkan() {
			defer w.warmFieldMeshes(s)
		} else if s.UsesCoreMapBatch() {
			defer w.warmCoreFieldMeshes(s)
		}
	}
	if len(w.blendedVani) != 0 {
		f := render.ViewFrustum(s.View, s.VisibilityProjection())
		for _, placement := range w.blendedVani {
			asset, matrix := placement.asset, placement.matrix
			center := transformPoint(asset.center, matrix)
			if asset.visible(s, f, matrix, center) {
				w.queueBlendedVani(s, asset, matrix, center)
			}
		}
	}
	visible := w.visibleBlendedVani
	if len(visible) == 0 {
		return
	}
	batch := &w.vaniBatch
	order := w.vaniBlendOrder[:0]
	for i, placement := range visible {
		order = append(order, vaniDepthKey(placement.depth, uint32(i)))
	}
	slices.Sort(order)
	w.vaniBlendOrder = order
	w.vaniBlendIDs = w.vaniBlendIDs[:0]
	for _, key := range order {
		w.vaniBlendIDs = append(w.vaniBlendIDs, visible[uint32(key)].placement)
	}
	firstPlacement := batch.Placements(w.vaniBlendIDs)
	for i := 0; i < len(order); {
		first := visible[uint32(order[i])]
		if model := first.model; model != nil {
			runLen := 1
			// Multiple parts can overlap. Grouping those draws by part would
			// interleave placements in a different alpha compositing order.
			for len(model.Parts) == 1 && i+runLen < len(order) {
				next := visible[uint32(order[i+runLen])]
				if next.model != model || next.lod != first.lod {
					break
				}
				runLen++
			}
			for p := range model.Parts {
				part := &model.Parts[p]
				batch.AddTranslucent(part.meshAtLOD(first.lod), part.Tex, true, firstPlacement+i, runLen)
			}
			i += runLen
			continue
		}
		asset := first.asset
		asset.updatePose(w.elapsed)
		runLen := 1
		if len(asset.parts) == 1 {
			for i+runLen < len(order) && visible[uint32(order[i+runLen])].asset == asset {
				runLen++
			}
		}
		for _, part := range asset.parts {
			batch.AddTranslucent(part.mesh, part.texture, !asset.unlit, firstPlacement+i, runLen)
		}
		i += runLen
	}
	batch.DrawTranslucent(s)
	w.clearBlendedVANI()
}

func (v *vaniAsset) frameAt(elapsed float64) int {
	return VANIFrame(elapsed, v.count, v.frameMilliseconds)
}

func VANIMeshIndices(faces []world.Face) []uint32 {
	indices := make([]uint32, 0, len(faces)*3)
	for _, face := range faces {
		indices = append(indices, uint32(face[0]), uint32(face[1]), uint32(face[2]))
	}
	return indices
}

func FillVANIVertices(dst []render.Vertex, src []world.Vertex) {
	for i, v := range src {
		dst[i] = render.Vertex{Pos: render.V3(v.Pos), Normal: render.V3(v.Normal), UV: v.UV}
	}
}

// VANIFrame selects the native looping pose at the given time in seconds.
func VANIFrame(elapsed float64, count int, interval int32) int {
	if count <= 0 {
		return 0
	}
	if interval <= 0 {
		interval = 33
	}
	return int(math.Mod(math.Floor(max(0, elapsed)*1000/float64(interval)), float64(count)))
}

// Eager dungeon placements keep all authored transforms and filter into scratch
// storage; animation bounds encompass every frame, not just the current pose.
func (v *vaniAsset) drawCulled(s *render.Scene3D, elapsed float64, f render.Frustum) {
	if v.radius <= 0 {
		v.draw(s, elapsed)
		return
	}
	all := v.worlds
	v.visibleWorlds = v.visibleWorlds[:0]
	for _, matrix := range all {
		if v.visible(s, f, matrix, transformPoint(v.center, matrix)) {
			v.visibleWorlds = append(v.visibleWorlds, matrix)
		}
	}
	v.worlds = v.visibleWorlds
	v.draw(s, elapsed)
	v.worlds = all
}

func (v *vaniAsset) visible(s *render.Scene3D, f render.Frustum, matrix render.M4, center render.V3) bool {
	radius := v.radius * sphereScale(matrix)
	return radius <= 0 || f.SphereVisible(center, radius) && render.ClipSphereVisible(s.ClipPlane, center, radius) && !s.OccludedSphere(center, radius)
}

// LayoutVaniPreview owns the animated meshes for one editor cursor preview.
type LayoutVaniPreview struct {
	asset *vaniAsset
}

func (a *Assets) BuildLayoutVaniPreview(file string) (*LayoutVaniPreview, error) {
	asset, err := loadVani(a, file)
	if err != nil {
		return nil, err
	}
	return &LayoutVaniPreview{asset}, nil
}

func (v *LayoutVaniPreview) Draw(s *render.Scene3D, worlds []render.M4, elapsed float64) {
	v.asset.worlds = worlds
	v.asset.draw(s, elapsed)
	v.asset.worlds = nil
}

func (v *LayoutVaniPreview) Close() {
	if v != nil {
		v.asset.close()
	}
}
