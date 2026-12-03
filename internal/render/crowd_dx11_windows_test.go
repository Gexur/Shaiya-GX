//go:build integration

package render

import (
	"bytes"
	"math"
	"runtime"
	"testing"
	"unsafe"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/render/dx11"
	"github.com/go-gl/glfw/v3.4/glfw"
)

func TestDX11CrowdClothAndEffects(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := glfw.Init(); err != nil {
		t.Fatal(err)
	}
	defer glfw.Terminate()
	glfw.WindowHint(glfw.ClientAPI, glfw.NoAPI)
	glfw.WindowHint(glfw.Visible, glfw.False)
	window, err := glfw.CreateWindow(128, 96, "GX DX11 crowd integration", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer window.Destroy()
	width, height := window.GetFramebufferSize()
	device, err := dx11.Open(unsafe.Pointer(window.GetWin32Window()), width, height)
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	s := NewDX11Scene3D(device)
	defer s.Delete()
	s.View, s.Proj = Identity(), Identity()
	vertices := []Vertex{
		{Pos: V3{-.6, -.5, .5}, UV: [2]float32{0, 0}},
		{Pos: V3{.6, -.5, .5}, UV: [2]float32{1, 0}},
		{Pos: V3{0, .7, .5}, UV: [2]float32{.5, 1}},
	}
	indices := []uint32{0, 2, 1}
	mesh, err := NewDX11Mesh(device, vertices, indices)
	if err != nil {
		t.Fatal(err)
	}
	defer mesh.Delete()
	texture := func(r, g, b byte) *Texture {
		t.Helper()
		source := img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{r, g, b, 180}}}
		tex, err := UploadDX11Texture(device, source, source, false)
		if err != nil {
			t.Fatal(err)
		}
		return tex
	}
	red, blue := texture(240, 35, 20), texture(30, 80, 220)
	defer red.Delete()
	defer blue.Delete()
	capture := func(draw func()) []byte {
		t.Helper()
		if err := device.Clear([4]float32{.15, .2, .3, 1}); err != nil {
			t.Fatal(err)
		}
		s.Begin()
		draw()
		if err := s.DX11Error(); err != nil {
			t.Fatal(err)
		}
		pixels, err := device.Capture()
		if err != nil {
			t.Fatal(err)
		}
		return pixels.Pix
	}

	posed := append([]Vertex(nil), vertices...)
	posed[2].Pos[0] += .23
	posed[0].Pos[1] -= .1
	posedMesh, err := NewDX11Mesh(device, posed, indices)
	if err != nil {
		t.Fatal(err)
	}
	defer posedMesh.Delete()
	moved := Identity()
	moved[12] = .2
	wantCloth := capture(func() {
		s.DrawCloth(mesh, red, Identity(), .5, 1)
		s.DrawCloth(posedMesh, red, moved, .5, 1)
	})
	gotCloth := capture(func() {
		var cloth ClothCrowd
		defer cloth.Delete()
		for i, pose := range [][]Vertex{vertices, posed} {
			if !cloth.Queue(s, mesh, red, uint64(i+1), 1, pose, [...]M4{Identity(), moved}[i]) {
				t.Fatal("cape pose was rejected")
			}
		}
		before := DrawCalls()
		cloth.Draw(s)
		if DrawCalls()-before != 1 || cloth.UploadOps != 1 {
			t.Fatal("two cape poses should use one upload and one draw")
		}
	})
	if !bytes.Equal(wantCloth, gotCloth) {
		t.Fatal("instanced cape pixels differ from serial DX11")
	}
	if !device.CanCompactMap() {
		return
	}

	drawEffects := func() {
		s.DrawEffect(mesh, red, Identity(), [4]float32{.8, .6, 1, .5}, 4, 5)
		s.DrawEffect(mesh, blue, moved, [4]float32{1, 1, .75, .65}, 4, 5, true)
		s.DrawEffect(mesh, red, moved, [4]float32{1, .6, 1, .4}, 4, 1)
	}
	wantEffects := capture(drawEffects)
	gotEffects := capture(func() {
		before := DrawCalls()
		s.BeginEffects()
		drawEffects()
		s.EndEffects()
		if DrawCalls()-before != 2 {
			t.Fatal("three effects in two consecutive blend modes should use two draws")
		}
	})
	if !bytes.Equal(wantEffects, gotEffects) {
		t.Fatal("batched effect pixels differ from serial DX11")
	}

	wantGear := capture(func() {
		s.SetInstances([]M4{Identity()})
		s.DrawEquipmentInstanced(mesh, red, .5)
		s.SetInstances([]M4{moved})
		s.DrawEquipmentInstanced(posedMesh, blue, -1)
	})
	gotGear := capture(func() {
		var gear EquipmentCrowd
		defer gear.Delete()
		if !gear.Queue(s, mesh, red, []M4{Identity()}, .5) || !gear.Queue(s, posedMesh, blue, []M4{moved}, -1) {
			t.Fatal("rigid equipment was rejected")
		}
		before := DrawCalls()
		gear.Draw(s)
		if DrawCalls()-before != 1 {
			t.Fatal("two compatible rigid equipment groups should use one draw")
		}
	})
	if !bytes.Equal(wantGear, gotGear) {
		t.Fatal("packed weapon and shield pixels differ from serial DX11")
	}

	skinVertices := make([]SkinVertex, len(vertices))
	for i, v := range vertices {
		skinVertices[i] = SkinVertex{Pos: v.Pos, UV: v.UV, Normal: V3{0, 1, 0}, Weight: 1}
	}
	skin, err := NewDX11SkinMesh(device, skinVertices, indices)
	if err != nil {
		t.Fatal(err)
	}
	defer skin.Delete()
	instances := []SkinInstance{s.CrowdSkinInstance(Identity()), s.CrowdSkinInstance(moved)}
	instances[0].Palette = [4]int32{0, 1, int32(math.Float32bits(.2))}
	instances[1].Palette = [4]int32{1, 1}
	groups := []SkinGroup{
		{Mesh: skin, Texture: red, TwoSided: true, Count: 1, AlphaRef: .5},
		{Mesh: skin, Texture: blue, TwoSided: true, Unlit: true, First: 1, Count: 1, AlphaRef: .5},
	}
	secondBone := Identity()
	secondBone[13] = .18
	palettes := CrowdPalettes{Matrices: []M4{Identity(), secondBone}}
	wantSkin := capture(func() {
		if err := device.SetCrowdPalette(skinPaletteMatrices(palettes.Matrices)); err != nil {
			t.Fatal(err)
		}
		var scratch [dx11.MaxInstances]dx11.Instance
		if err := drawDX11SkinGroups(device, s, groups, instances, .7, scratch[:]); err != nil {
			t.Fatal(err)
		}
	})
	gotSkin := capture(func() {
		k := NewDX11Skinner(device)
		defer k.Delete()
		before := DrawCalls()
		k.DrawCrowd(s, groups, instances, &palettes, .7)
		if DrawCalls()-before != 1 {
			t.Fatal("two compatible skin groups should use one draw")
		}
	})
	if !bytes.Equal(wantSkin, gotSkin) {
		t.Fatal("packed skinned pixels differ from ordinary DX11 instancing")
	}

}
