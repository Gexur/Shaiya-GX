//go:build integration

package dx11

import (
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
