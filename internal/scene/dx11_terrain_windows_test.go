//go:build integration

package scene

import (
	"bytes"
	"image"
	"image/color"
	"os"
	"path"
	"runtime"
	"testing"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/dx11"
)

func TestDX11FieldTerrain(t *testing.T) {
	data := os.Getenv("SHAIYA_DATA")
	if data == "" {
		t.Skip("set SHAIYA_DATA to a loose GX data directory")
	}
	arc, err := archive.OpenDirectory(data)
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()

	raw, err := arc.ReadFile("World/1.wld")
	if err != nil {
		t.Fatal(err)
	}
	field, err := world.ParseWLD(raw)
	if err != nil {
		t.Fatal(err)
	}
	w := &World{WLD: field}
	if !w.heightsOnly() || w.side < 65 {
		t.Fatal("map 1 has no usable terrain")
	}
	decoder := NewAssets(arc)
	var tile decodedTexture
	var tileSize float32
	for _, layer := range field.Layers {
		if layer.Texture != "" {
			tile = decoder.readTexture("Terrain/Detail/" + DDSName(path.Base(layer.Texture)))
			if tile.err == nil {
				tileSize = layer.TileSize
				break
			}
		}
	}
	if tile.texture.RGBA == nil && tile.texture.DDS == nil {
		t.Fatalf("load map 1 terrain texture: %v", tile.err)
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	win, err := platform.Open(platform.Config{Title: "GX DX11 terrain", Width: 320, Height: 240, Hidden: true, NoClientAPI: true})
	if err != nil {
		t.Fatal(err)
	}
	defer win.Close()
	width, height := win.GetFramebufferSize()
	device, err := dx11.Open(unsafe.Pointer(win.GetWin32Window()), width, height)
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()

	assets := NewDX11Assets(arc, device, "")
	texture := assets.uploadTexture(tile.texture, true)
	if !texture.Valid() {
		t.Fatalf("upload terrain texture: %v", assets.RenderError())
	}
	defer texture.Delete()
	const cells = 64
	start := (w.side - 1 - cells) / 8 * 4
	vertices, indices := outTerrain(w, start, start, cells, cells, 0, 0)
	mesh := assets.uploadMesh(vertices, indices, true)
	if err := assets.RenderError(); err != nil {
		t.Fatal(err)
	}
	defer mesh.Delete()

	center := float32(start+cells/2) * w.step
	ground := w.Height(center, center)
	view := render.LookAtLH(render.V3{center, ground + 150, center}, render.V3{center, ground, center}, render.V3{0, 0, 1})
	projection := render.OrthoOffCenterLH(-32, 32, -24, 24, 0.1, 512)
	scene := render.NewDX11Scene3D(device)
	scene.View, scene.Proj = view, projection
	mask := assets.uploadTexture(img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{255, 255, 255, 255}}}, false)
	if !mask.Valid() {
		t.Fatalf("upload terrain mask: %v", assets.RenderError())
	}
	defer mask.Delete()
	reference := assets.newMesh(vertices, indices)
	defer reference.Delete()
	if err := assets.RenderError(); err != nil {
		t.Fatal(err)
	}
	drawTerrain := func(mesh *render.Mesh, ranges []render.TerrainRange, wantCalls int) *image.RGBA {
		t.Helper()
		if err := device.Clear([4]float32{1, 0, 1, 1}); err != nil {
			t.Fatal(err)
		}
		before := render.DrawCalls()
		scene.Begin()
		scene.SetTerrainRanges(ranges)
		scene.DrawTerrainSplats(mesh, []render.TerrainSplat{{Tile: texture, Mask: mask, TileSize: tileSize}}, nil, nil, len(ranges))
		scene.End()
		if err := scene.DX11Error(); err != nil {
			t.Fatal(err)
		}
		if calls := render.DrawCalls() - before; calls != wantCalls {
			t.Fatalf("terrain used %d draws, want %d", calls, wantCalls)
		}
		frame, err := device.Capture()
		if err != nil {
			t.Fatal(err)
		}
		return frame
	}
	split := uint32(len(indices) / 6 * 3)
	for _, gap := range []uint32{6, 192} {
		ranges := []render.TerrainRange{{Count: split}, {First: split + gap, Count: uint32(len(indices)) - split - gap}}
		want := drawTerrain(reference, ranges, 2)
		for range 2 {
			got := drawTerrain(mesh, ranges, 1)
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatalf("compact terrain changed frame pixels for a gap of %d indices", gap)
			}
		}
	}
	clear := color.RGBA{R: 255, B: 255, A: 255}
	scene.ClipPlane = [4]float32{1, 0, 0, -center}
	clipped := drawTerrain(mesh, nil, 1)
	left := clipped.RGBAAt(width/4, height/2) == clear
	right := clipped.RGBAAt(width*3/4, height/2) == clear
	if left == right {
		t.Fatalf("terrain clip plane should clear one side, got left=%t right=%t", left, right)
	}
	scene.ClipPlane = [4]float32{}
	drawTerrain(mesh, nil, 1)
	green := assets.uploadTexture(img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{0, 255, 0, 255}}}, false)
	if !green.Valid() {
		t.Fatalf("upload UI texture: %v", assets.RenderError())
	}
	defer green.Delete()
	blue := assets.uploadTexture(img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{0, 0, 255, 255}}}, false)
	if !blue.Valid() {
		t.Fatalf("upload second sprite texture: %v", assets.RenderError())
	}
	defer blue.Delete()
	overlayMask := assets.uploadTexture(img.Texture{RGBA: &img.RGBA{
		W: 1, H: 1, Pix: []byte{255, 255, 255, 128},
	}}, false)
	if !overlayMask.Valid() {
		t.Fatalf("upload overlay mask: %v", assets.RenderError())
	}
	defer overlayMask.Delete()
	layers := []render.TerrainSplat{
		{Tile: texture, Mask: mask, TileSize: tileSize},
		{Tile: green, Mask: overlayMask, TileSize: 4},
		{Tile: blue, Mask: overlayMask, TileSize: 8},
	}
	drawLayers := func(grouped bool, wantCalls int) *image.RGBA {
		t.Helper()
		if err := device.Clear([4]float32{1, 0, 1, 1}); err != nil {
			t.Fatal(err)
		}
		before := render.DrawCalls()
		scene.Begin()
		if grouped {
			scene.DrawTerrainSplats(mesh, layers, nil, nil, 0)
		} else {
			for i, layer := range layers {
				scene.DrawTerrainLayer(mesh, layer, nil, nil, i == 0)
			}
		}
		scene.End()
		if err := scene.DX11Error(); err != nil {
			t.Fatal(err)
		}
		if calls := render.DrawCalls() - before; calls != wantCalls {
			t.Fatalf("terrain layers used %d draws, want %d", calls, wantCalls)
		}
		frame, err := device.Capture()
		if err != nil {
			t.Fatal(err)
		}
		return frame
	}
	serial, grouped := drawLayers(false, 3), drawLayers(true, 2)
	if !bytes.Equal(serial.Pix, grouped.Pix) {
		t.Fatal("grouped terrain changed the pixels from ordered layer draws")
	}
	sprites := render.NewDX11Sprites(16, device)
	defer sprites.Delete()
	sprites.Begin(width, height)
	before := render.DrawCalls()
	sprites.Draw(green, 4, 4, 32, 32, 0, 0, 1, 1, [4]float32{1, 1, 1, 1})
	sprites.Draw(blue, 16, 16, 32, 32, 0, 0, 1, 1, [4]float32{1, 1, 1, 1})
	sprites.End()
	if calls := render.DrawCalls() - before; calls != 1 {
		t.Fatalf("the two sprite textures used %d draws, want one", calls)
	}
	if err := sprites.DX11Error(); err != nil {
		t.Fatal(err)
	}
	frame, err := device.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if got := frame.RGBAAt(8, 8); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("DX11 sprite pixel = %v, want opaque green", got)
	}
	if got := frame.RGBAAt(20, 20); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("DX11 overlapping sprite pixel = %v, want opaque blue", got)
	}
	centerPixel := frame.RGBAAt(width/2, height/2)
	if centerPixel.R == 255 && centerPixel.G == 0 && centerPixel.B == 255 {
		t.Fatal("the terrain did not cover the center of the view")
	}
	t.Logf("DX11 map 1 drew %d triangles on %s", len(indices)/3, device.AdapterName())
}
