package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"log"
)

// Resolution and screen mode changes commit on OK; other graphics controls keep
// their existing live preview. Cancel never changes the display.
func (a *App) applyDisplaySettings() bool {
	if a.gameMenu == nil {
		return true
	}
	mode := platform.WindowMode(a.gameMenu.Settings.DisplayMode)
	screen := a.gameMenu.Settings.ScreenMode
	a.gameMenu.Settings.DisplayMode = mode
	if a.displayConfigured && mode == a.appliedDisplay && screen == a.appliedScreen {
		return true
	}
	available := mode == (platform.DisplayMode{})
	for _, candidate := range a.gameMenu.DisplayModes {
		available = available || candidate == mode
	}
	requested := mode
	if !available || a.cfg.ApplyDisplayMode == nil && mode != (platform.DisplayMode{}) {
		// A saved size this window cannot offer (a maximized one, say) keeps
		// the current display without a message or blocking the other settings.
		log.Printf("display mode %s is not available", mode.Label())
		mode, requested = a.appliedDisplay, platform.DisplayMode{}
		a.gameMenu.Settings.DisplayMode = mode
		a.gameMenu.DisplayError = ""
		if screen == a.appliedScreen {
			return true
		}
	}
	if a.cfg.ApplyDisplayMode != nil {
		if err := a.cfg.ApplyDisplayMode(requested, screen); err != nil {
			log.Printf("apply display mode: %v", err)
			a.displayConfigured = false
			a.gameMenu.DisplayError = a.tr(12245)
			a.gameMenu.Settings.DisplayMode, a.gameMenu.Settings.ScreenMode = a.appliedDisplay, a.appliedScreen
			return false
		}
	}
	a.appliedDisplay, a.appliedScreen, a.displayConfigured = mode, screen, true
	a.gameMenu.DisplayError = ""
	return true
}
