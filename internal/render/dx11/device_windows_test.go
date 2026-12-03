//go:build integration

package dx11

import (
	"image/color"
	"runtime"
	"testing"
	"unsafe"

	"github.com/go-gl/glfw/v3.4/glfw"
)

func TestPresentAndResize(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := glfw.Init(); err != nil {
		t.Fatal(err)
	}
	defer glfw.Terminate()

	glfw.WindowHint(glfw.ClientAPI, glfw.NoAPI)
	window, err := glfw.CreateWindow(320, 240, "GX DX11 integration", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer window.Destroy()

	width, height := window.GetFramebufferSize()
	d, err := Open(unsafe.Pointer(window.GetWin32Window()), width, height)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if d.AdapterName() == "" {
		t.Fatal("DXGI returned an empty adapter name")
	}
	t.Logf("DXGI adapter: %s", d.AdapterName())

	if err := d.Clear([4]float32{0.1, 0.2, 0.4, 1}); err != nil {
		t.Fatal(err)
	}
	texture, err := d.UploadRGBA(1, 1, []byte{16, 192, 64, 255})
	if err != nil {
		t.Fatal(err)
	}
	defer texture.Close()
	triangle := []Vertex{
		{Position: [4]float32{-1, -1, 0, 1}, Color: [4]float32{1, 1, 1, 1}},
		{Position: [4]float32{1, -1, 0, 1}, Color: [4]float32{1, 1, 1, 1}},
		{Position: [4]float32{0, 1, 0, 1}, Color: [4]float32{1, 1, 1, 1}},
	}
	mesh, err := d.UploadMesh(triangle, []uint32{0, 1, 2})
	if err != nil {
		t.Fatal(err)
	}
	defer mesh.Close()
	clipFromObject := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0.25, 1}
	if err := d.DrawMesh(mesh, texture, clipFromObject); err != nil {
		t.Fatal(err)
	}
	for i := range triangle {
		triangle[i].Position[2] = 0.75
		triangle[i].Color[1] = 0
	}
	if err := d.Draw(triangle, texture, true); err != nil {
		t.Fatal(err)
	}
	frame, err := d.Capture()
	if err != nil {
		t.Fatal(err)
	}
	want := color.RGBA{R: 16, G: 192, B: 64, A: 255}
	if got := frame.RGBAAt(width/2, height/2); got != want {
		t.Fatalf("center pixel = %v, want %v after depth testing", got, want)
	}
	if err := d.Present(false); err != nil {
		t.Fatal(err)
	}

	window.SetSize(480, 270)
	glfw.PollEvents()
	resizedWidth, resizedHeight := window.GetFramebufferSize()
	if resizedWidth == width && resizedHeight == height {
		t.Fatal("window resize did not change framebuffer dimensions")
	}
	if err := d.Resize(resizedWidth, resizedHeight); err != nil {
		t.Fatal(err)
	}
	if err := d.Clear([4]float32{0.4, 0.2, 0.1, 1}); err != nil {
		t.Fatal(err)
	}
	if err := d.Present(true); err != nil {
		t.Fatal(err)
	}

	d.Close()
	if err := d.Present(false); err == nil {
		t.Fatal("present after closing the device succeeded")
	}
}
