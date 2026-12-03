package platform

import (
	"fmt"

	"github.com/go-gl/glfw/v3.4/glfw"
)

// ScreenMode is how the window occupies its monitor.
type ScreenMode int

const (
	ScreenWindowed ScreenMode = iota
	ScreenBorderless
	ScreenFullscreen
)

func (s ScreenMode) Valid() bool { return s >= ScreenWindowed && s <= ScreenFullscreen }

// FixedFullscreen reports that fullscreen always uses the desktop resolution:
// Wayland has no client video mode changes.
func (w *Window) FixedFullscreen() bool { return glfw.GetPlatform() == glfw.PlatformWayland }

// ApplyDisplay changes the screen mode. The resolution sizes an ordinary
// window or selects the exclusive fullscreen video mode; borderless always
// covers the desktop.
func (w *Window) ApplyDisplay(mode DisplayMode, screen ScreenMode) (err error) {
	if !screen.Valid() || !mode.Valid() {
		return fmt.Errorf("invalid display mode %dx%d screen %d", mode.Width, mode.Height, screen)
	}
	defer func() {
		if failure := recover(); failure != nil {
			if e, ok := failure.(*glfw.Error); ok {
				err = fmt.Errorf("display change: %w", e)
			} else {
				panic(failure)
			}
		}
	}()
	if screen == ScreenWindowed {
		w.leaveScreen()
		return w.ApplyDisplayMode(mode)
	}
	mode = WindowMode(mode)
	if screen == w.screen && (screen == ScreenBorderless || mode == w.screenMode) {
		return nil
	}
	w.leaveScreen() // also restores the desktop video mode before reading it
	monitor := w.displayMonitor()
	if monitor == nil || monitor.GetVideoMode() == nil {
		return fmt.Errorf("no monitor available")
	}
	desktop := *monitor.GetVideoMode()
	if w.GetAttrib(glfw.Maximized) != 0 {
		w.Restore()
	}
	x, y := 0, 0
	if glfw.GetPlatform() != glfw.PlatformWayland {
		x, y = w.GetPos()
	}
	w.windowedX, w.windowedY = x, y
	w.screen, w.screenMode = screen, mode
	if screen == ScreenBorderless && glfw.GetPlatform() == glfw.PlatformWin32 {
		mx, my := monitor.GetPos()
		w.SetAttrib(glfw.Decorated, glfw.False)
		w.SetMonitor(nil, mx, my, desktop.Width, desktop.Height, glfw.DontCare)
		return nil
	}
	target := desktop
	if screen == ScreenFullscreen && !w.FixedFullscreen() {
		target = fullscreenMode(monitor.GetVideoModes(), mode, desktop)
	}
	// Elsewhere borderless is the desktop video mode without focus-loss
	// minimizing.
	autoIconify := glfw.False
	if screen == ScreenFullscreen {
		autoIconify = glfw.True
	}
	w.SetAttrib(glfw.AutoIconify, autoIconify)
	w.SetMonitor(monitor, 0, 0, target.Width, target.Height, target.RefreshRate)
	return nil
}

// fullscreenMode is the fastest video mode of the wanted size, or the desktop's.
func fullscreenMode(modes []*glfw.VidMode, want DisplayMode, desktop glfw.VidMode) glfw.VidMode {
	best := desktop
	found := false
	for _, v := range modes {
		if v.Width == want.Width && v.Height == want.Height && (!found || v.RefreshRate > best.RefreshRate) {
			best, found = *v, true
		}
	}
	return best
}

func (w *Window) leaveScreen() {
	if w.screen == ScreenWindowed {
		return
	}
	width, height := w.normalSize.Width, w.normalSize.Height
	maximized := w.maximized
	if w.GetMonitor() == nil {
		w.SetAttrib(glfw.Decorated, glfw.True)
	}
	w.SetMonitor(nil, w.windowedX, w.windowedY, width, height, glfw.DontCare)
	w.screen, w.screenMode = ScreenWindowed, DisplayMode{}
	w.normalSize.Width, w.normalSize.Height = width, height
	if maximized {
		w.Maximize()
		w.maximized = true
	}
}
