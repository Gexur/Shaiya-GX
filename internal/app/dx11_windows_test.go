//go:build integration

package app

import (
	"os"
	"runtime"
	"testing"
	"time"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render/dx11"
	"github.com/Spelunkern/Shaiya-GX/internal/testworld"
)

func TestDX11LoginAndWorldFrame(t *testing.T) {
	data := os.Getenv("SHAIYA_DATA")
	if data == "" {
		t.Skip("set SHAIYA_DATA to a loose GX data directory")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const width, height = 640, 480
	win, err := platform.Open(platform.Config{Title: "GX DX11 world", Width: width, Height: height, Hidden: true, NoClientAPI: true})
	if err != nil {
		t.Fatal(err)
	}
	defer win.Close()
	device, err := dx11.Open(unsafe.Pointer(win.GetWin32Window()), width, height)
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	arc, err := archive.OpenDirectory(data)
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	a, err := New(Config{DX11: NewDX11Config(device, ""), ParityCapture: true}, arc)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	draw := func() {
		t.Helper()
		if err := device.Clear([4]float32{0, 0, 0, 1}); err != nil {
			t.Fatal(err)
		}
		if err := a.DrawDX11(width, height); err != nil {
			t.Fatalf("draw screen %d: %v", a.screen, err)
		}
	}
	draw()
	if a.login3 == nil {
		t.Fatal("login backdrop did not load")
	}
	state, world, _, _ := testworld.Enter(t)
	a.state, a.world, a.screen = state, world, screenCharacters
	deadline := time.Now().Add(45 * time.Second)
	for !a.InWorld() || !a.SceneReady() {
		if time.Now().After(deadline) || a.state == nil {
			t.Fatalf("map %d did not become ready, loading=%t", state.MapID, a.loading.active)
		}
		a.Update(&platform.Input{}, width, height, 1.0/60)
		draw()
	}
	draw()
	if a.wv.draws.WorldGeometry == 0 || a.wv.draws.UI == 0 {
		t.Fatalf("world frame did not submit terrain and UI: %+v", a.wv.draws)
	}
	if _, err := device.Capture(); err != nil {
		t.Fatal(err)
	}
	t.Logf("DX11 map %d on %s: %+v", state.MapID, device.AdapterName(), a.wv.draws)
}
