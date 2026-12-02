//go:build integration

package render

import (
	"bytes"
	"os"
	"runtime"
	"testing"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

func TestCore33EquipmentMultiDrawPreservesPixels(t *testing.T) {
	if os.Getenv("SHAIYA_TEST_RENDER") != "1" {
		t.Skip("requires GL")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	window, err := platform.Open(platform.Config{Title: "equipment batch", Width: 64, Height: 64, Hidden: true, OpenGL33: true})
	if err != nil {
		t.Fatal(err)
	}
	defer window.Close()
	if err := InitWithOptions(InitOptions{Core33: true}); err != nil {
		t.Fatal(err)
	}
	s, err := NewScene3D()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Delete()
	s.View, s.Proj, s.Ambient = Identity(), Identity(), .8
	var meshes [6]*Mesh
	var textures [6]*Texture
	for i := range meshes {
		verts := []Vertex{
			{Pos: V3{-.19, -.19, .5}, Normal: V3{0, 1, 0}},
			{Pos: V3{0, .19, .5}, Normal: V3{0, 1, 0}},
			{Pos: V3{.19, -.19, .5}, Normal: V3{0, 1, 0}},
		}
		indices := []uint32{0, 1, 2}
		if i == 2 {
			indices = []uint32{0, 2, 1}
		}
		meshes[i] = NewMesh(verts, indices)
		defer meshes[i].Delete()
		textures[i] = Upload(img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{225, uint8(48 * i), 155, 120}}})
		defer textures[i].Delete()
	}
	var batch EquipmentCrowd
	defer batch.Delete()
	draw := func(batched bool, shifted float32) ([]byte, int) {
		gl.Viewport(0, 0, 64, 64)
		gl.DepthMask(true)
		gl.ClearColor(.05, .1, .2, 1)
		gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
		s.Begin()
		ResetDrawCalls()
		for i := range meshes {
			world := Identity()
			world[12], world[13] = float32(i%3-1)*.5+shifted, float32(i/3)*.5-.4
			worlds := []M4{world}
			if i == 0 || i == len(meshes)-1 {
				world[13] += .23
				worlds = append(worlds, world)
			}
			ref := float32(-1)
			if i == 3 {
				ref = .5
			}
			if batched {
				batch.Queue(s, meshes[i], textures[i], worlds, ref)
			} else {
				s.SetInstances(worlds)
				s.DrawEquipmentInstanced(meshes[i], textures[i], ref)
			}
		}
		if batched {
			batch.Draw(s)
		}
		pixels := make([]byte, 64*64*4)
		gl.ReadPixels(0, 0, 64, 64, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&pixels[0]))
		return pixels, DrawCalls()
	}
	for _, shift := range []float32{0, .12} {
		want, before := draw(false, shift)
		got, after := draw(true, shift)
		if !bytes.Equal(want, got) || before != 6 || after != 3 {
			t.Fatalf("equipment pixel parity=%v; calls %d -> %d", bytes.Equal(want, got), before, after)
		}
	}
	if code := gl.GetError(); code != gl.NO_ERROR {
		t.Fatalf("GL error %#x", code)
	}
}
