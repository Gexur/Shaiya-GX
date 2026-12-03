//go:build linux || windows

// Command shaiya is the windowed client.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/app"
	"github.com/Spelunkern/Shaiya-GX/internal/audio"
	"github.com/Spelunkern/Shaiya-GX/internal/clientlog"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func init() { platform.LockMainThread() }

func main() { os.Exit(clientMain()) }

func clientMain() (code int) {
	diagnostics := startDiagnostics()
	defer diagnostics.Close()
	interactive := true
	defer func() {
		if value := recover(); value != nil {
			diagnostics.fail(fmt.Errorf("unexpected client failure: %v", value), interactive, debug.Stack())
			code = 1
		}
	}()
	dataDir := flag.String("data", os.Getenv("SHAIYA_DATA"), "loose data directory (defaults to data beside the executable)")
	worldMips := flag.String("world-mips", "", "directory of precomputed world texture mip levels")
	login := flag.String("login", "127.0.0.1:31000", "login server address")
	worldPort := flag.Int("world-port", 31010, "world server port")
	width := flag.Int("w", 1024, "window width")
	height := flag.Int("h", 768, "window height")
	volume := flag.Float64("volume", 0.6, "master audio volume (0..1; screenshots are silent)")
	verbose := flag.Bool("verbose", false, "include detailed client diagnostics")
	vkCheck := flag.Bool("vk-check", false, "check Vulkan 1.3 device and sprite drawing without game data and exit")
	rendererOption := flag.String("renderer", "", "graphics API for this launch: auto, vulkan, opengl (plus dx11 on Windows)")
	vkValidation := flag.Bool("vk-validation", false, "enable the Vulkan validation layer")
	shot := flag.String("screenshot", "", "render offscreen to this PNG and exit")
	shotScreen := flag.String("screenshot-screen", "login", "offscreen scene: login | servers | chars | create | faction | world-*")
	shotParity := flag.Bool("screenshot-parity", false, "use fixed preview inputs and hide live performance metrics in an offline capture")
	autoSelect := flag.Int("autoplay-select", -1, "with -autoplay: stop at character select on this slot")
	autoCast := flag.Int("autoplay-cast-slot", 0, "with -autoplay: activate slot 1..10 and wait for cast start")
	autoplay := flag.String("autoplay", "", "account to log in with (SHAIYA_PASSWORD) offscreen until in world, then save -screenshot")
	mapPreview := flag.String("map-preview", "", "display a WLD draft using the GX world renderer")
	mapStem := flag.String("map-stem", "", "asset stem for the WLD draft (defaults to its filename without extension)")
	mapParent := flag.Uint64("map-parent", 0, "native X11 parent for the embedded map preview")
	mapEmbed := flag.Bool("map-embed", false, "expose the map preview window for embedding in GX Studio")
	flag.Parse()
	clientlog.SetVerbose(*verbose || *vkCheck)
	if *vkCheck {
		interactive = false
		if err := checkVulkanGraphics(*vkValidation); err != nil {
			diagnostics.fail(err, false, nil)
			return 1
		}
		return 0
	}
	interactive = *shot == "" && *autoplay == ""
	if *shotParity && (*shot == "" || *autoplay != "") {
		diagnostics.fail(fmt.Errorf("-screenshot-parity requires an offline -screenshot"), interactive, nil)
		return 1
	}
	if *width <= 0 || *height <= 0 {
		diagnostics.fail(fmt.Errorf("invalid framebuffer dimensions %dx%d", *width, *height), interactive, nil)
		return 1
	}
	if *dataDir == "" {
		if dir, err := app.ExecutableClientFolder(); err == nil {
			if info, err := os.Stat(filepath.Join(dir, "data")); err == nil && info.IsDir() {
				*dataDir = filepath.Join(dir, "data")
			}
		}
	}
	if *autoCast < 0 || *autoCast > 10 {
		diagnostics.fail(fmt.Errorf("-autoplay-cast-slot must be 0..10"), interactive, nil)
		return 1
	}
	if *dataDir != "" {
		diagnostics.data(*dataDir)
		if abs, err := filepath.Abs(*dataDir); err == nil {
			app.SetClientFolder(filepath.Dir(abs))
		}
	}
	if *dataDir == "" {
		diagnostics.fail(fmt.Errorf("place the data folder beside Shaiya GX, or set -data / SHAIYA_DATA"), interactive, nil)
		return 1
	}
	if *mapPreview != "" {
		if err := runMapPreview(*dataDir, *mapPreview, *mapStem, *width, *height, *vkValidation, *mapEmbed, uintptr(*mapParent)); err != nil {
			diagnostics.fail(err, false, nil)
			return 1
		}
		return 0
	}
	if *worldMips != "" {
		info, err := os.Stat(*worldMips)
		if err != nil || !info.IsDir() {
			diagnostics.fail(fmt.Errorf("world mip reference is not a directory: %q", *worldMips), interactive, nil)
			return 1
		}
		clientlog.Debugf("World mip reference: %s", *worldMips)
	}
	cfg := app.Config{
		LoginAddr: *login, WorldPort: *worldPort, Version: proto.ClientVersion,
		Volume: *volume, ParityCapture: *shotParity, WorldMips: img.MipReference(*worldMips),
	}
	preference, err := app.StartupRenderer()
	if err != nil {
		log.Printf("Renderer setting: %v", err)
	}
	if *rendererOption != "" {
		var ok bool
		preference, ok = platform.ParseRenderer(*rendererOption)
		if !ok {
			diagnostics.fail(fmt.Errorf("invalid -renderer %q: use auto, vulkan, opengl (plus dx11 on Windows)", *rendererOption), interactive, nil)
			return 1
		}
	}
	err = tryClientRenderer(preference, func(api platform.RendererPreference) error {
		if *shot != "" && *autoplay == "" && api == platform.RendererVulkan {
			return runVulkanScreenshot(*dataDir, cfg, *width, *height, *shot, *shotScreen, *vkValidation)
		}
		return run(*dataDir, cfg, *width, *height, api, *vkValidation, *shot, *shotScreen, *autoplay, *autoSelect, *autoCast)
	})
	if err != nil {
		diagnostics.fail(err, interactive, nil)
		return 1
	}
	return 0
}

func run(dataDir string, cfg app.Config, w, h int, api platform.RendererPreference, validation bool, shot, shotScreen, autoUser string, autoSelect, autoCast int) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	arc, err := archive.OpenDirectory(dataDir)
	if err != nil {
		return fmt.Errorf("open game data %q: %w", dataDir, err)
	}
	defer arc.Close()
	if shot == "" && autoUser == "" && cfg.Volume > 0 {
		if _, ok := arc.Lookup("Sound/Music/bgm_title.ogg"); ok {
			audio.Prewarm(arc.ReadFile, "Sound/Music/bgm_title.ogg")
		}
	}
	restoreSize := true
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "w" || f.Name == "h" {
			restoreSize = false
		}
	})
	windowConfig := platform.Config{
		Title: "Shaiya GX", IconDir: filepath.Join(dataDir, "icon"), Width: w, Height: h,
		Hidden: autoUser != "" || shot != "", RememberSize: true, RestoreSize: restoreSize,
	}
	var win *platform.Window
	var graphics clientGraphics
	switch api {
	case platform.RendererOpenGL:
		win, graphics, err = openGLClient(windowConfig, &cfg)
	case platform.RendererDX11:
		win, graphics, err = openDX11Client(windowConfig, &cfg)
	default:
		win, graphics, err = openVulkanClient(windowConfig, &cfg, validation)
	}
	if err != nil {
		return graphicsStartupError{err}
	}
	defer win.Close()
	defer graphics.close()
	fw, fh := win.GetFramebufferSize()
	if fw <= 0 || fh <= 0 {
		fw, fh = w, h
	}
	if windowConfig.Hidden {
		cfg.Volume = 0
	}
	cfg.RememberLayout = !windowConfig.Hidden
	cfg.DisplayModes, cfg.ApplyDisplayMode = win.DisplayModes, win.ApplyDisplayMode
	cfg.CurrentDisplayMode = win.CurrentDisplayMode
	cfg.OverrideDisplay = !restoreSize
	a, err := app.New(cfg, arc)
	if err != nil {
		return graphicsStartupError{fmt.Errorf("initialize client resources: %w", err)}
	}
	defer a.Close()
	defer graphics.drain()
	cursors := a.LoadCursors(win)
	defer cursors.Close()
	queue := win.InstallInput()
	queue.SetSwapMouse(a.MouseButtonsSwapped())
	gpu := ""
	if cfg.DX11 != nil {
		gpu = cfg.DX11.Adapter
	} else if cfg.VulkanFrame != nil {
		gpu = cfg.VulkanFrame.Device().Name()
	} else {
		gpu, _ = render.GPUName()
	}
	var auto *app.Autoplay
	inWorld := false
	if autoUser != "" {
		auto = &app.Autoplay{User: autoUser, Password: os.Getenv("SHAIYA_PASSWORD"), StopAtSelect: autoSelect >= 0, Slot: autoSelect, CastSlot: uint8(autoCast), WaitResult: shotScreen == "world-projectile"}
	}
	screenshots := gameScreenshots{}
	defer screenshots.close()
	lastWidth, lastHeight := fw, fh
	started := false
	frame := func(dt float64, finalCapture bool) error {
		screenshots.poll(a)
		fw, fh := win.GetFramebufferSize()
		if fw > 0 && fh > 0 {
			lastWidth, lastHeight = fw, fh
		}
		in := queue.Frame()
		if auto != nil && auto.Inject(a, &in, dt) {
			inWorld = true
		}
		a.Update(&in, lastWidth, lastHeight, dt)
		fw, fh = win.GetFramebufferSize() // display changes preserve context but resize its targets
		queue.SetMouseLook(a.MouseLookActive())
		queue.SetSwapMouse(a.MouseButtonsSwapped())
		if fw <= 0 || fh <= 0 {
			if auto == nil {
				return nil
			}
			fw, fh = lastWidth, lastHeight
		}
		cursors.Set(a.CursorIndex(fw, fh))
		saveOffline := finalCapture && shot != ""
		saveInGame := !windowConfig.Hidden && in.HasKey(platform.KeyScreenshot) && a.InWorld() && screenshots.writing == nil
		pixels, err := graphics.draw(a, fw, fh, saveOffline || saveInGame)
		if err != nil {
			if !started {
				return graphicsStartupError{err}
			}
			return err
		}
		if !started {
			started = true
			log.Printf("Client ready %s GPU=%q framebuffer=%dx%d", api.Label(), gpu, fw, fh)
		}
		if saveOffline {
			return saveCapturePNG(shot, pixels)
		}
		if saveInGame && pixels != nil {
			screenshots.write(pixels, time.Now())
		}
		return nil
	}
	if shot != "" && auto == nil {
		if err := a.Preview(shotScreen); err != nil {
			return err
		}
		for i := 0; !a.SceneReady(); i++ {
			if i >= 240 {
				return fmt.Errorf("preview scene did not finish streaming")
			}
			if err := frame(0, false); err != nil {
				return err
			}
		}
		for i := range 3 {
			if err := frame(.25, i == 2); err != nil {
				return err
			}
		}
		fmt.Println("saved", shot)
		return nil
	}
	if auto != nil {
		last := platform.Time()
		deadline := last + 30
		var loadingMap uint16
		loaded := float32(-1)
		for win.Poll() && !inWorld && ctx.Err() == nil {
			now := platform.Time()
			mapID, progress, loading := auto.LoadingProgress(a)
			if loading && (mapID != loadingMap || progress > loaded) {
				loadingMap, loaded, deadline = mapID, progress, now+30
				clientlog.Debugf("Autoplay: map %d loading %.0f%%", mapID, progress*100)
			}
			if now > deadline {
				if loading {
					return fmt.Errorf("autoplay: map %d loading stopped at %.0f%% for 30 s", mapID, loaded*100)
				}
				return fmt.Errorf("autoplay: destination not reached after 30 s")
			}
			if err := frame(now-last, false); err != nil {
				return err
			}
			last = now
		}
		if ctx.Err() != nil {
			return nil
		}
		if !inWorld {
			return fmt.Errorf("autoplay: window closed before reaching its destination")
		}
		for range 30 { // let the view fill in
			if err := frame(1.0/60, false); err != nil {
				return err
			}
		}
		return frame(1.0/60, true)
	}
	last := platform.Time()
	var pacer framePacer
	for win.Poll() && !a.Quit && ctx.Err() == nil {
		now := platform.Time()
		if err := frame(now-last, false); err != nil {
			return err
		}
		last = now
		if win.Minimized() {
			time.Sleep(time.Second / 60)
		}
		pacer.wait(a.FrameLimit())
	}
	return nil
}
