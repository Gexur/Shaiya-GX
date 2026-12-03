//go:build integration

package app

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/dx11"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// TestWindowsRendererComparison measures completed offscreen frames or steady
// frame presentation. Use a fresh process for each API and scene.
func TestWindowsRendererComparison(t *testing.T) {
	api, data := os.Getenv("GX_MEASURE_API"), os.Getenv("SHAIYA_DATA")
	if api == "" || data == "" {
		t.Skip("set GX_MEASURE_API and SHAIYA_DATA to run the renderer comparison")
	}
	present := clientMeasureInt(t, "GX_MEASURE_PRESENT", 0, 0, 1) != 0
	n := clientMeasureInt(t, "GX_MEASURE_FRAMES", 180, 30, 30000)
	width := clientMeasureInt(t, "GX_MEASURE_WIDTH", 1280, 320, 3840)
	height := clientMeasureInt(t, "GX_MEASURE_HEIGHT", 720, 200, 2160)
	actors := clientMeasureInt(t, "GX_MEASURE_ACTORS", 0, 0, 400)
	equipped := clientMeasureInt(t, "GX_MEASURE_EQUIPPED", 0, 0, 1) != 0
	glow := clientMeasureInt(t, "GX_MEASURE_GLOW", 0, 0, 2)
	details := clientMeasureInt(t, "GX_MEASURE_DETAILS", 2, 0, 2)
	aa := clientMeasureInt(t, "GX_MEASURE_AA", 0, 0, 1) != 0
	scene := os.Getenv("GX_MEASURE_MAP")
	switch scene {
	case "", "village":
		scene = "village"
	case "center":
	default:
		t.Fatalf("unknown GX_MEASURE_MAP %q", scene)
	}
	distance := clientMeasureInt(t, "GX_MEASURE_DISTANCE", 2, 0, 2)
	camera := os.Getenv("GX_MEASURE_CAMERA")
	switch camera {
	case "", "fixed":
		camera = "fixed"
	case "sweep", "anchored", "orbit":
	default:
		t.Fatalf("unknown GX_MEASURE_CAMERA %q", camera)
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	t.Setenv("GX_CONFIG_DIR", t.TempDir())
	win, err := platform.Open(platform.Config{
		Title: "GX renderer comparison", Width: width, Height: height, Hidden: !present,
		OpenGL33: api == "opengl", NoClientAPI: api != "opengl",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer win.Close()
	width, height = win.GetFramebufferSize()
	cfg := Config{ParityCapture: true}
	clear := [4]float32{0, 0, 0, 1}
	var draw func(*App) error
	var finish, drain func() error
	var videoMemory func() (uint64, uint64)
	var dx11AssetMemory func() dx11.AssetMemory
	var adapter string
	switch api {
	case "dx11":
		device, err := dx11.Open(unsafe.Pointer(win.GetWin32Window()), width, height)
		if err != nil {
			t.Fatal(err)
		}
		defer device.Close()
		adapter, cfg.DX11 = device.AdapterName(), NewDX11Config(device, "")
		draw = func(a *App) error {
			if err := device.Clear(clear); err != nil {
				return err
			}
			if err := a.DrawDX11(width, height); err != nil {
				return err
			}
			if present {
				return device.Present(false)
			}
			return nil
		}
		finish = device.Finish
		videoMemory = device.VideoMemory
		dx11AssetMemory = device.AssetMemory
	case "vulkan":
		if present {
			window, err := vulkan.OpenWindow(win.Window, false)
			if err != nil {
				t.Fatal(err)
			}
			defer window.Close()
			window.SetVSync(false)
			device := window.Device()
			device.EnableTextureBatches()
			adapter = device.Name()
			videoMemory = device.GPUMemory
			var frames [vulkan.FramesInFlight]*vulkan.Frame
			defer func() {
				_ = window.Drain()
				for _, frame := range frames {
					if frame != nil {
						frame.Close()
					}
				}
			}()
			for i := range frames {
				frame, err := device.NewFrame(uint32(width), uint32(height), false)
				if err != nil {
					t.Fatal(err)
				}
				frames[i] = frame
			}
			cfg.VulkanFrame = frames[0]
			slot := 0
			draw = func(a *App) error {
				if err := window.WaitForSlot(slot); err != nil {
					return err
				}
				frame := frames[slot]
				a.SetVulkanFrame(frame, slot)
				a.Draw(width, height)
				_, err := window.PresentAsync(width, height, slot, frame, clear)
				slot = (slot + 1) % len(frames)
				return err
			}
			drain = window.Drain
			break
		}
		device, err := vulkan.Open(false)
		if err != nil {
			t.Fatal(err)
		}
		defer device.Close()
		device.EnableTextureBatches()
		adapter = device.Name()
		videoMemory = device.GPUMemory
		frame, err := device.NewFrame(uint32(width), uint32(height), false)
		if err != nil {
			t.Fatal(err)
		}
		defer frame.Close()
		cfg.VulkanFrame = frame
		draw = func(a *App) error {
			a.Draw(width, height)
			return frame.Render(clear)
		}
	case "opengl":
		if err := render.InitWithOptions(render.InitOptions{Core33: true}); err != nil {
			t.Fatal(err)
		}
		adapter, _ = render.GPUName()
		draw = func(a *App) error {
			gl.Viewport(0, 0, int32(width), int32(height))
			gl.ClearColor(0, 0, 0, 1)
			gl.DepthMask(true)
			gl.ClearDepth(1)
			gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
			a.Draw(width, height)
			if present {
				win.SwapBuffers()
			}
			return nil
		}
		finish = func() error {
			gl.Finish()
			if code := gl.GetError(); code != gl.NO_ERROR {
				return fmt.Errorf("OpenGL frame error %#x", code)
			}
			return nil
		}
	default:
		t.Fatalf("unknown GX_MEASURE_API %q", api)
	}
	if present && finish != nil {
		drain, finish = finish, nil
	}
	arc, err := archive.OpenDirectory(data)
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	a, err := New(cfg, arc)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if drain != nil {
		defer func() { _ = drain() }()
	}
	a.gameMenu.Settings = ui.DefaultClientSettings()
	a.gameMenu.Settings.Glow = glow
	a.gameMenu.Settings.Details = details
	a.gameMenu.Settings.AntiAliasing = aa
	a.gameMenu.Settings.VisualDistance = distance
	preview := "world-stream"
	if scene == "center" {
		preview = "world-stream-seam"
	}
	if err := a.Preview(preview); err != nil {
		t.Fatal(err)
	}
	pos := a.wv.pos
	if actors > 0 {
		for i := range actors {
			id := uint32(100 + i)
			x, z := pos[0]+float32(i%20-10)*1.6, pos[2]+float32(i/20)*1.8
			shape := &proto.UserShape{ID: id, Height: 2, Name: fmt.Sprintf("Actor%03d", i)}
			if equipped {
				id = proto.BotIDBase + uint32(i+1)
				shape.ID = id
				shape.Race, shape.Gender = uint8(i%4), uint8(i/4%2)
				classes := [4][3]uint8{{0, 1, 5}, {2, 3, 4}, {2, 3, 4}, {0, 1, 2}}
				shape.Class = classes[shape.Race][i/8%3]
				weapon := [3]uint8{1, 11, 14}
				shape.Equipment[5] = [3]uint8{weapon[i/5%len(weapon)], 1, 15}
				if i%3 == 0 {
					shape.Equipment[6] = [3]uint8{19, 1, 0}
				}
				shape.Equipment[7] = [3]uint8{24, uint8(1 + i%40), 0}
			}
			a.state.Entities[id] = &game.Entity{ID: id, Kind: game.KindUser,
				X: x, Y: a.wv.world.Height(x, z), Z: z, Shape: shape,
			}
		}
	}
	cameraFrame := 0
	step := func() {
		t.Helper()
		if present && !win.Poll() {
			t.Fatal("comparison window closed")
		}
		a.Update(&platform.Input{}, width, height, 1.0/60)
		if actors > 0 || camera != "fixed" {
			angle := float64(cameraFrame) * 2 * math.Pi / 120
			sin := float32(math.Sin(angle))
			eye, target := render.V3{0, 8, -17}, render.V3{0, 2, 10}
			switch camera {
			case "sweep":
				eye[0], target[0] = sin*12, sin*4.8
			case "orbit":
				cos := float32(math.Cos(angle))
				eye[0], eye[2] = sin*17, -cos*17
				target[0], target[2] = -sin*10, cos*10
			}
			if a.SceneReady() {
				cameraFrame++
			}
			a.wv.cameraReady = true
			a.wv.cameraEye, a.wv.cameraTarget = pos.Add(eye), pos.Add(target)
		}
		if err := draw(a); err != nil {
			t.Fatal(err)
		}
	}
	wait := func() {
		t.Helper()
		if finish != nil {
			if err := finish(); err != nil {
				t.Fatal(err)
			}
		}
	}
	for i := 0; i < 500 && !a.SceneReady(); i++ {
		step()
		wait()
	}
	if !a.SceneReady() {
		t.Fatal("fixture did not finish loading")
	}
	cameraFrame = 0
	for range 120 {
		step()
		wait()
	}
	cached := 0
	for _, actor := range a.wv.actors {
		if actor.character != nil {
			cached++
		}
	}
	if cached != actors || a.wv.draws.WorldGeometry == 0 {
		t.Fatalf("render fixture incomplete: cached actors=%d/%d, draws=%+v", cached, actors, a.wv.draws)
	}
	if equipped {
		capes := 0
		for _, actor := range a.wv.actors {
			if actor.character.HasCloak() {
				capes++
			}
		}
		if capes == 0 || a.wv.crowdBatch.Stats.Rigid == 0 {
			t.Fatalf("equipped fixture requires visible gear and loaded capes: capes=%d crowd=%+v", capes, a.wv.crowdBatch.Stats)
		}
		t.Logf("equipped_bots=%d capes=%d", actors, capes)
	}
	kernel := windows.NewLazySystemDLL("kernel32.dll")
	counter := kernel.NewProc("QueryPerformanceCounter")
	frequency := kernel.NewProc("QueryPerformanceFrequency")
	var ticksPerSecond int64
	if ok, _, err := frequency.Call(uintptr(unsafe.Pointer(&ticksPerSecond))); ok == 0 || ticksPerSecond <= 0 {
		t.Fatalf("QueryPerformanceFrequency: %v", err)
	}
	ticks := func() int64 {
		var value int64
		if ok, _, err := counter.Call(uintptr(unsafe.Pointer(&value))); ok == 0 {
			t.Fatalf("QueryPerformanceCounter: %v", err)
		}
		return value
	}
	values := make([]float64, n)
	draws := make([]float64, n)
	var submission, completionWait []float64
	if finish != nil {
		submission, completionWait = make([]float64, n), make([]float64, n)
	}
	msPerTick := 1000 / float64(ticksPerSecond)
	started := ticks()
	for i := range values {
		start := ticks()
		step()
		if finish != nil {
			submitted := ticks()
			wait()
			done := ticks()
			submission[i] = float64(submitted-start) * msPerTick
			completionWait[i] = float64(done-submitted) * msPerTick
			values[i] = float64(done-start) * msPerTick
		} else {
			values[i] = float64(ticks()-start) * msPerTick
		}
		draws[i] = float64(render.DrawCalls())
	}
	if drain != nil {
		if err := drain(); err != nil {
			t.Fatal(err)
		}
		t.Logf("present_calls_per_sec=%.1f (including final GPU drain)", float64(n)*float64(ticksPerSecond)/float64(ticks()-started))
	}
	r := clientMeasureSummary(values)
	t.Logf("api=%s adapter=%q target=%dx%d actors=%d map1_scene=%s distance=%d camera=%s glow=%d details=%d aa=%t present=%t frames=%d p50_ms=%.3f p95_ms=%.3f p99_ms=%.3f mean_ms=%.3f",
		api, adapter, width, height, actors, scene, distance, camera, glow, details, aa, present, r.Samples, r.P50, r.P95, r.P99, r.Mean)
	drawStats := clientMeasureSummary(draws)
	t.Logf("draw_calls_p50=%.0f draw_calls_p95=%.0f last_world_draws=%+v last_crowd=%+v", drawStats.P50, drawStats.P95, a.wv.draws, a.wv.crowdBatch.Stats)
	if videoMemory != nil {
		used, capacity := videoMemory()
		t.Logf("video_memory_usage_bytes=%d capacity_bytes=%d", used, capacity)
	}
	if dx11AssetMemory != nil {
		t.Logf("dx11_asset_memory_bytes=%+v", dx11AssetMemory())
	}
	if finish != nil {
		cpu, wait := clientMeasureSummary(submission), clientMeasureSummary(completionWait)
		t.Logf("submission_p50_ms=%.3f submission_p95_ms=%.3f completion_wait_p50_ms=%.3f completion_wait_p95_ms=%.3f draw_calls=%d",
			cpu.P50, cpu.P95, wait.P50, wait.P95, render.DrawCalls())
	}
}
