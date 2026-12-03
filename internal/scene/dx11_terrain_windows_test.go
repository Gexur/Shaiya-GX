//go:build integration

package scene

import (
	"os"
	"path"
	"runtime"
	"testing"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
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
	assets := NewAssets(arc)
	var tile decodedTexture
	for _, layer := range field.Layers {
		if layer.Texture != "" {
			tile = assets.readTexture("Terrain/Detail/" + DDSName(path.Base(layer.Texture)))
			if tile.err == nil {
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

	texture, err := device.UploadTexture(tile.texture)
	if err != nil {
		t.Fatal(err)
	}
	defer texture.Close()
	const cells = 64
	start := (w.side - 1 - cells) / 8 * 4
	vertices, indices := outTerrain(w, start, start, cells, cells, 0, 0)
	payload := make([]dx11.Vertex, len(vertices))
	for i, v := range vertices {
		payload[i] = dx11.Vertex{
			Position: [4]float32{v.Pos[0], v.Pos[1], v.Pos[2], 1},
			UV:       v.UV,
			Color:    [4]float32{1, 1, 1, 1},
		}
	}
	mesh, err := device.UploadMesh(payload, indices)
	if err != nil {
		t.Fatal(err)
	}
	defer mesh.Close()

	center := float32(start+cells/2) * w.step
	ground := w.Height(center, center)
	view := render.LookAtLH(render.V3{center, ground + 150, center}, render.V3{center, ground, center}, render.V3{0, 0, 1})
	projection := render.OrthoOffCenterLH(-32, 32, -24, 24, 0.1, 512)
	if err := device.Clear([4]float32{1, 0, 1, 1}); err != nil {
		t.Fatal(err)
	}
	if err := device.DrawMesh(mesh, texture, view.Mul(projection)); err != nil {
		t.Fatal(err)
	}
	frame, err := device.Capture()
	if err != nil {
		t.Fatal(err)
	}
	centerPixel := frame.RGBAAt(width/2, height/2)
	if centerPixel.R == 255 && centerPixel.G == 0 && centerPixel.B == 255 {
		t.Fatal("the terrain did not cover the center of the view")
	}
	t.Logf("DX11 map 1 drew %d triangles on %s", len(indices)/3, device.AdapterName())
}
