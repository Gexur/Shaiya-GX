package render

import (
	"math"
	"testing"
)

func TestTerrainOcclusionRequiresWholeBounds(t *testing.T) {
	o := NewTerrainOcclusion(160, 90)
	view := Identity()
	proj := PerspectiveFovLH(math.Pi/2, 16.0/9, .1, 100)
	o.Reset(view, proj)
	o.Occluder(V3{-20, -20, 5}, V3{20, -20, 5}, V3{0, 20, 5})
	if !o.Box(V3{-.2, -.2, 10}, V3{.2, .2, 11}) {
		t.Fatal("fully hidden object not culled")
	}
	for _, box := range [][2]V3{{{-.2, -.2, 2}, {.2, .2, 3}}, {{-.2, -.2, .05}, {.2, .2, 11}}, {{-100, -.2, 10}, {.2, .2, 11}}} {
		if o.Box(box[0], box[1]) {
			t.Fatal("visible/near-clipped/partially covered bounds culled", box)
		}
	}
	s := &Scene3D{View: view, Proj: proj, Occlusion: o}
	s.ClipPlane = [4]float32{0, 1, 0, 0}
	if s.OccludedBox(V3{-.2, -.2, 10}, V3{.2, .2, 11}) {
		t.Fatal("reflection inherited main-camera mask")
	}
	o.Reset(view, proj)
	if o.Box(V3{-.2, -.2, 10}, V3{.2, .2, 11}) {
		t.Fatal("stale visibility survived reset")
	}
}

func TestTerrainOcclusionWitnessKeepsVisibleBoxes(t *testing.T) {
	o := NewTerrainOcclusion(160, 90)
	o.Reset(Identity(), PerspectiveFovLH(math.Pi/2, 16.0/9, .1, 100))
	o.Occluder(V3{-20, -20, 5}, V3{20, -20, 5}, V3{20, 20, 5})
	o.Occluder(V3{-20, -20, 5}, V3{20, 20, 5}, V3{-20, 20, 5})
	if !o.PointMayBeHidden(V3{0, 0, 8}) || !o.BoxHidden(V3{-.1, -.1, 7}, V3{.1, .1, 9}) || o.Culled != 0 {
		t.Fatal("hidden point did not require refinement or worker query updated stats")
	}
	if o.PointMayBeHidden(V3{0, 0, 4}) || o.BoxHidden(V3{-.1, -.1, 4}, V3{.1, .1, 9}) {
		t.Fatal("visible witness failed to rule out a hidden box")
	}
	if o.PointMayBeHidden(V3{100, 0, 8}) || !o.PointMayBeHidden(V3{0, 0, .05}) {
		t.Fatal("offscreen or unprojectable witness mishandled")
	}
}
func TestSteppedTerrainHidesBelowHillTop(t *testing.T) {
	o := NewTerrainOcclusion(160, 90)
	view := LookAtLH(V3{32, 5, -20}, V3{32, 4, 60}, V3{0, 1, 0})
	proj := PerspectiveFovLH(math.Pi/2, 16.0/9, .1, 200)
	o.Reset(view, proj)
	o.Occluder(V3{0, 10, 0}, V3{64, 10, 0}, V3{64, 10, 64})
	o.Occluder(V3{0, 10, 0}, V3{64, 10, 64}, V3{0, 10, 64})
	lo, hi := V3{31, 1, 70}, V3{33, 3, 72}
	if o.Box(lo, hi) {
		t.Fatal("top above the ray falsely occluded")
	}
	o.Occluder(V3{0, 0, 0}, V3{64, 0, 0}, V3{64, 10, 0})
	o.Occluder(V3{0, 0, 0}, V3{64, 10, 0}, V3{0, 10, 0})
	if !o.Box(lo, hi) {
		t.Fatal("hill front failed to occlude")
	}
}

func TestLabelOcclusionRequiresCompleteRectangle(t *testing.T) {
	o := NewTerrainOcclusion(160, 90)
	view, proj := Identity(), PerspectiveFovLH(math.Pi/2, 16.0/9, .1, 100)
	o.Reset(view, proj)
	o.Occluder(V3{-20, -20, 5}, V3{20, -20, 5}, V3{20, 20, 5})
	o.Occluder(V3{-20, -20, 5}, V3{20, 20, 5}, V3{-20, 20, 5})
	s := &Scene3D{View: view, Proj: proj, Occlusion: o}
	if !s.OccludedLabel(V3{0, 0, 10}, 600, 340, 80, 13, 1280, 720) {
		t.Fatal("hidden label submitted")
	}
	if s.OccludedLabel(V3{0, 0, 10}, 0, 0, 80, 13, 1280, 720) {
		t.Fatal("partially offscreen label culled")
	}
	if !s.PointHidden(V3{0, 0, 10}) || s.PointHidden(V3{0, 0, 2}) {
		t.Fatal("point occlusion does not follow the wall")
	}
	if s.OccludedLabel(V3{0, 0, 2}, 600, 340, 80, 13, 1280, 720) {
		t.Fatal("foreground label culled")
	}
}

func TestOccluderSharedEdgesAndNearClipping(t *testing.T) {
	view := LookAtLH(V3{}, V3{0, 0, 1}, V3{0, 1, 0})
	proj := PerspectiveFovLH(math.Pi/4, 16.0/9, .1, 500)
	o := NewTerrainOcclusion(256, 144)
	o.Reset(view, proj)
	// A wall of small triangles must hide like one surface.
	for x := -10; x < 10; x++ {
		for y := -10; y < 10; y++ {
			a, b := V3{float32(x), float32(y), 8}, V3{float32(x + 1), float32(y), 8}
			c, d := V3{float32(x), float32(y + 1), 8}, V3{float32(x + 1), float32(y + 1), 8}
			o.Occluder(a, b, c)
			o.Occluder(b, d, c)
		}
	}
	if !o.BoxHidden(V3{-1.5, -1, 20}, V3{1.5, 1, 22}) {
		t.Fatal("seams in a tessellated wall left openings")
	}
	if o.BoxHidden(V3{-1, -1, 4}, V3{1, 1, 6}) {
		t.Fatal("wall hid an object in front of it")
	}
	// A side wall continuing behind the camera still hides what is beyond it.
	o.Reset(view, proj)
	o.Occluder(V3{2, -50, -50}, V3{2, 100, 60}, V3{2, -50, 60})
	if !o.BoxHidden(V3{4, -.5, 12}, V3{5, .5, 13}) {
		t.Fatal("near-clipped wall was discarded")
	}
	if o.BoxHidden(V3{0, -.5, 12}, V3{1, .5, 13}) {
		t.Fatal("wall hid an object on the camera side")
	}
}

func TestOccluderParallelMatchesSerial(t *testing.T) {
	view := LookAtLH(V3{}, V3{0, 0, 1}, V3{0, 1, 0})
	proj := PerspectiveFovLH(math.Pi/4, 16.0/9, .1, 500)
	a, b := NewTerrainOcclusion(128, 72), NewTerrainOcclusion(128, 72)
	a.Reset(view, proj)
	b.Reset(view, proj)
	work := func(o *TerrainOcclusion, lo, hi int) {
		for i := lo; i < hi; i++ {
			x, z := float32(i%16-8), float32(5+i%7)
			o.Occluder(V3{x, -3, z}, V3{x + 1, -3, z}, V3{x, 3, z + 1})
		}
	}
	work(a, 0, 400)
	b.Parallel(400, 8, work)
	for i := range a.depth {
		if a.depth[i] != b.depth[i] {
			t.Fatalf("cell %d: %v != %v", i, a.depth[i], b.depth[i])
		}
	}
}
