package app

import (
	"log"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// A blob is a 2r square of the original shadow texture (data/shadow.png in GX
// data) at the actor position raised .05, tilted to the plane through terrain
// heights at (x-1,z+1), (x+1,z+1) and (x,z-1) (flat in dungeons), alpha
// blended without depth writes: radius .5 for monsters, .3 for users and NPCs.
// All blobs of a frame share one draw.
const (
	blobLift          = .05
	blobMonsterRadius = .5
	blobActorRadius   = .3
)

type blobShadows struct {
	texture    *render.Texture
	mesh       *render.Mesh
	loaded     bool
	vertices   []render.Vertex
	indices    []uint32
	candidates []shadowCaster
}

type shadowCaster struct {
	position render.V3
	radius   float32
}

func (a *App) drawOtherShadows() {
	if a.scene3d.UsesDX11() {
		return
	}
	v := a.wv
	s := a.scene3d
	if v == nil || v.world == nil || s.Shadow || s.ClipPlane != ([4]float32{}) || !a.clientSettings().OtherShadows {
		return
	}
	frustum := render.ViewFrustum(s.View, s.VisibilityProjection())
	a.drawBlobs(a.prepareOtherShadows(frustum))
}

func (a *App) prepareOtherShadows(frustum render.Frustum) []shadowCaster {
	v := a.wv
	b := &v.blobs
	b.candidates = b.candidates[:0]
	add := func(c *scene.Character, radius float32) {
		if c == nil || c.Hidden || c.CorpseFade > 0 {
			return
		}
		p := render.V3{c.World[12], c.World[13], c.World[14]}
		if !frustum.SphereVisible(p, max(1, radius)) {
			return
		}
		b.candidates = append(b.candidates, shadowCaster{position: p, radius: radius})
	}
	for id, r := range v.actors {
		if e := a.state.Entities[id]; e != nil && !e.Dead && !e.Concealed {
			add(r.character, blobActorRadius)
		}
	}
	for _, m := range v.mobs {
		if m.actor != nil && m.entity != nil && !m.entity.Dead {
			add(m.actor.Character, blobMonsterRadius)
		}
	}
	for _, n := range v.npcs {
		if n.actor != nil {
			add(n.actor.Character, blobActorRadius)
		}
	}
	return b.candidates
}

// shadowMap creates the shared silhouette target on first use.
func (a *App) shadowMap() *render.ShadowMap {
	v := a.wv
	if !v.shadowAttempted {
		v.shadowAttempted = true
		var err error
		v.shadow, err = a.scene3d.NewShadowMap()
		if err != nil {
			log.Printf("actor shadows: %v", err)
		}
	}
	return v.shadow
}

func (a *App) drawBlobs(casters []shadowCaster) {
	b := a.prepareBlobs(casters)
	if b == nil {
		return
	}
	if a.scene3d.UsesVulkan() {
		a.scene3d.DrawStreamedTinted(b.vertices, b.indices, b.texture, [4]float32{0, 0, 0, 1})
		return
	}
	if b.mesh == nil {
		b.mesh = render.NewStreamMesh()
	}
	if a.scene3d.UsesOpenGL33() {
		b.mesh.StreamSharedIndices(b.vertices, b.indices)
	} else {
		b.mesh.Stream(b.vertices, b.indices)
	}
	// Black tinted by the texture alpha, alpha blended without depth writes.
	a.scene3d.DrawTinted(b.mesh, b.texture, render.Identity(), [4]float32{0, 0, 0, 1}, true, false)
}

func (a *App) prepareBlobs(casters []shadowCaster) *blobShadows {
	b := &a.wv.blobs
	if len(casters) == 0 {
		return nil
	}
	if !b.loaded {
		b.loaded = true
		b.texture = a.assets.Texture("shadow.png")
	}
	if b.texture == nil {
		return nil
	}
	b.vertices, b.indices = b.vertices[:0], b.indices[:0]
	for _, c := range casters {
		b.add(a.wv.world, c.position, c.radius)
	}
	return b
}

func (b *blobShadows) add(w *scene.World, p render.V3, r float32) {
	var gx, gz float32
	if w.HasTerrain() {
		h1, h2, h3 := w.Height(p[0]-1, p[2]+1), w.Height(p[0]+1, p[2]+1), w.Height(p[0], p[2]-1)
		gx, gz = (h2-h1)/2, ((h1+h2)/2-h3)/2
	}
	base := uint32(len(b.vertices))
	for _, c := range [4][2]float32{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		dx, dz := c[0]*r, c[1]*r
		b.vertices = append(b.vertices, render.Vertex{
			Pos:    render.V3{p[0] + dx, p[1] + blobLift + dx*gx + dz*gz, p[2] + dz},
			Normal: render.V3{0, 1, 0},
			UV:     [2]float32{(c[0] + 1) / 2, (1 - c[1]) / 2},
		})
	}
	b.indices = append(b.indices, base, base+1, base+2, base, base+2, base+3)
}
