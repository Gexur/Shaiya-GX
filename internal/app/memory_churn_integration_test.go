//go:build integration

package app

import (
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// TestClientMemoryChurn measures what crowds leaving and map changes leave
// behind: Go heap, estimated VRAM, shared caches and per-entity state.
func TestClientMemoryChurn(t *testing.T) {
	if os.Getenv("GX_MEASURE_MEMORY") != "1" || os.Getenv("SHAIYA_TEST_RENDER") != "1" {
		t.Skip("explicit GL measurement with local assets")
	}
	testClientMemoryChurn(t, false)
}

func TestVulkanClientMemoryChurn(t *testing.T) {
	if os.Getenv("GX_MEASURE_MEMORY") != "1" || os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("explicit Vulkan measurement with local assets")
	}
	testClientMemoryChurn(t, true)
}

func testClientMemoryChurn(t *testing.T, native bool) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	width, height := 1280, 720
	if native {
		width, height = 960, 540
	}
	var cfg Config
	var device *vulkan.Device
	gpuBytes := render.GPUBytes
	if native {
		var err error
		device, err = vulkan.Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
		if err != nil {
			t.Fatal(err)
		}
		defer device.Close()
		gpuBytes = func() uint64 { used, _ := device.GPUMemory(); return used }
		cfg.VulkanFrame, err = device.NewFrame(uint32(width), uint32(height), false)
		if err != nil {
			t.Fatal(err)
		}
		defer cfg.VulkanFrame.Close()
	} else {
		win, err := platform.Open(platform.Config{Title: "GX memory churn", Width: width, Height: height, Hidden: true})
		if err != nil {
			t.Fatal(err)
		}
		defer win.Close()
		if err := render.Init(false); err != nil {
			t.Fatal(err)
		}
	}
	arc, err := archive.OpenDirectory(os.Getenv("SHAIYA_DATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	a, err := New(cfg, arc)
	if err != nil {
		t.Fatal(err)
	}
	closed := false
	defer func() {
		if !closed {
			a.Close()
		}
	}()
	a.gameMenu.Settings = ui.DefaultClientSettings()
	a.gameMenu.Settings.SkillEffects = true
	if err := a.Preview("world-stream"); err != nil {
		t.Fatal(err)
	}
	var input platform.Input
	frame := func(dt float64) {
		a.Update(&input, width, height, dt)
		a.Draw(width, height)
		if native {
			if err := cfg.VulkanFrame.Render([4]float32{0, 0, 0, 1}); err != nil {
				t.Fatal(err)
			}
		} else {
			gl.Finish()
		}
	}
	ready := func() {
		if native && a.wv != nil {
			a.wv.world.EnableAsyncStreaming()
		}
		for i := 0; !a.SceneReady(); i++ {
			if i > 2000 {
				t.Fatal("scene did not load")
			}
			frame(0)
			time.Sleep(time.Millisecond)
		}
	}
	ready()
	type memorySample struct{ heap, rss, gpu uint64 }
	sample := func(label string) memorySample {
		for range 3 {
			frame(1.0 / 60)
		}
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		rss, _ := platform.ResidentBytes()
		used := memorySample{heap: m.HeapAlloc, rss: rss, gpu: gpuBytes()}
		t.Logf("%-14s heap=%6.1fMiB rss=%6.1fMiB vram=%6.1fMiB caches=%v",
			label, float64(used.heap)/(1<<20), float64(used.rss)/(1<<20), float64(used.gpu)/(1<<20), a.assets.CacheSizes())
		return used
	}
	// Equipment drawn from the real item table so waves wear varied gear.
	var gear [][3]uint8
	for _, typ := range []uint8{16, 17, 18, 19, 20, 21, 1, 2, 3, 5, 6, 7, 8} {
		for id := 1; id < 255; id++ {
			if a.itemsItem(typ, uint8(id)) != nil {
				gear = append(gear, [3]uint8{typ, uint8(id), 0})
			}
		}
	}
	start := sample("start")
	effects := []string{"Effect/CA_ice.EFT", "Effect/CA_fire.EFT", "Effect/Cwater.EFT"}
	waves, crowdFrames, settleFrames, emptyFrames, emptyStep := 6, 180, 30, 240, 1.0/60
	if native {
		waves, crowdFrames, settleFrames, emptyFrames, emptyStep = 3, 60, 3, 45, .1
	}
	for wave := 0; wave < waves; wave++ {
		base := uint32(100000 + wave*1000)
		for i := 0; i < 300; i++ {
			id := base + uint32(i)
			x := a.wv.pos[0] + float32(i%20-10)*3
			z := a.wv.pos[2] + float32(i/20-7)*3
			e := &game.Entity{ID: id, X: x, Y: a.wv.world.Height(x, z), Z: z}
			if i%6 == 5 {
				e.Kind, e.TypeID, e.MobHeightKnown = game.KindMob, uint16(1+(wave*37+i)%300), true
			} else {
				e.Kind = game.KindUser
				sh := &proto.UserShape{ID: id, Race: uint8(i % 4), Gender: uint8(i / 4 % 2), Class: [4][3]uint8{{0, 1, 5}, {2, 3, 4}, {2, 3, 4}, {0, 1, 2}}[i%4][i/8%3], Height: 2, Face: uint8(i % 5), Hair: uint8(i % 7), Name: fmt.Sprintf("Bot%d", id)}
				for slot := 0; slot < 6; slot++ {
					sh.Equipment[slot] = gear[(wave*300+i*7+slot*13)%len(gear)]
				}
				e.Shape = sh
			}
			a.state.Entities[id] = e
		}
		for f := 0; f < crowdFrames; f++ {
			if f%30 == 0 {
				for k := 0; k < 20; k++ {
					a.startSkillImpactAt(0, base+uint32((k*13+f)%300), effects[(k+wave)%len(effects)], 0, 0, false)
				}
			}
			frame(1.0 / 60)
		}
		sample(fmt.Sprintf("wave%d crowd", wave))
		// Sweeping while the crowd is present must keep every live actor intact.
		a.sweepActorAssets(true)
		if !a.assets.LiveActorResourcesIntact() {
			t.Fatalf("wave %d: sweeping freed a resource a live actor uses", wave)
		}
		for range settleFrames {
			frame(1.0 / 60)
		}
		if !native && gl.GetError() != gl.NO_ERROR {
			t.Fatalf("wave %d: GL error after sweeping", wave)
		}
		for i := 0; i < 300; i++ {
			delete(a.state.Entities, base+uint32(i))
		}
		for range emptyFrames {
			frame(emptyStep)
		}
		runtime.GC() // make weak actor references collectible before the scheduled sweep
		a.clock += actorSweepInterval
		if gone := sample(fmt.Sprintf("wave%d gone", wave)); gone.gpu > start.gpu+(32<<20) || gone.heap > start.heap+(16<<20) {
			t.Fatalf("wave %d did not return near baseline: start=%+v gone=%+v", wave, start, gone)
		}
		if caches := a.assets.CacheSizes(); caches["actors"] > 2 || caches["itemParts"] > 1 {
			t.Fatalf("wave %d left crowd resources after the scheduled sweep: %v", wave, caches)
		}
	}
	mapMemory := map[uint16]memorySample{}
	for i, mapID := range []uint16{2, 3, 18, 1, 2, 3, 18, 1} {
		a.state.MapID = mapID
		a.state.Entities = map[uint32]*game.Entity{}
		a.enterWorld()
		ready()
		used := sample(fmt.Sprintf("map%d #%d", mapID, i))
		if first, repeated := mapMemory[mapID]; repeated && (used.gpu > first.gpu+(16<<20) || used.heap > first.heap+(16<<20)) {
			t.Fatalf("map %d gained memory on revisit: first=%+v current=%+v", mapID, first, used)
		}
		mapMemory[mapID] = used
		// A streamed field keeps its own caches: no dungeon model may remain.
		if !a.wv.world.WLD.Dungeon && a.assets.CacheSizes()["models"] != 0 {
			t.Fatalf("map %d kept %d models of the previous dungeon", mapID, a.assets.CacheSizes()["models"])
		}
	}
	if native {
		var selectionBase, loginBase memorySample
		for cycle := range 3 {
			a.applyWorldPacket(proto.LogoutPacket())
			if a.wv != nil || a.screen != screenCharacters {
				t.Fatal("logout left the world active")
			}
			selection := sample(fmt.Sprintf("selection #%d", cycle))
			a.backToLogin("")
			login := sample(fmt.Sprintf("login #%d", cycle))
			if cycle == 0 {
				selectionBase, loginBase = selection, login
			} else if selection.gpu > selectionBase.gpu+(16<<20) || login.gpu > loginBase.gpu+(16<<20) ||
				selection.heap > selectionBase.heap+(16<<20) || login.heap > loginBase.heap+(16<<20) {
				t.Fatalf("selection or login retained map memory on cycle %d", cycle)
			}
			if cycle < 2 {
				if err := a.Preview("world-stream"); err != nil {
					t.Fatal(err)
				}
				ready()
				if a.login3 != nil || len(a.worlds) != 0 || a.menuShadow != nil {
					t.Fatal("entering gameplay retained menu scenes")
				}
			}
		}
		// Exercise real loading pictures without relying on a connected server.
		interfaces := len(a.cache)
		for _, mapID := range []uint16{1, 64, 18, 1} {
			a.beginMapLoading(mapID, false)
			a.Draw(width, height)
			if err := cfg.VulkanFrame.Render([4]float32{0, 0, 0, 1}); err != nil {
				t.Fatal(err)
			}
			art := a.loading.art
			if !art.Valid() {
				t.Fatalf("map %d did not upload its loading artwork", mapID)
			}
			a.clearMapLoading()
			if art.Valid() || len(a.cache) != interfaces {
				t.Fatalf("map %d kept its loading artwork", mapID)
			}
		}
		const largeWidth, largeHeight = 1440, 900
		smallWidth, smallHeight := width, height
		var resizedBase memorySample
		for cycle := range 3 {
			width, height = largeWidth, largeHeight
			if err := cfg.VulkanFrame.Resize(width, height); err != nil {
				t.Fatal(err)
			}
			sample(fmt.Sprintf("large #%d", cycle))
			width, height = smallWidth, smallHeight
			if err := cfg.VulkanFrame.Resize(width, height); err != nil {
				t.Fatal(err)
			}
			used := sample(fmt.Sprintf("small #%d", cycle))
			if cycle == 0 {
				resizedBase = used
			} else if used.gpu > resizedBase.gpu+(2<<20) || used.heap > resizedBase.heap+(8<<20) {
				t.Fatalf("resize cycle %d retained resources: first=%+v current=%+v", cycle, resizedBase, used)
			}
		}
		cfg.VulkanFrame.Reset()
		a.Close()
		closed = true
		cfg.VulkanFrame.Close()
		if left := gpuBytes(); left != 0 {
			t.Errorf("after closing app and frame, device retains %d bytes", left)
		}
	}
}
