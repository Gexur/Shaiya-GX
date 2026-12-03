package app

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

func hasChar(in *platform.Input, want rune) bool {
	return strings.ContainsRune(strings.ToLower(string(in.Chars)), want)
}

func (a *App) openGameMenu() {
	if a.gameMenu == nil {
		return
	}
	a.menuOpen = true
	if a.menuConfirm != nil {
		a.menuConfirm.Visible = false
	}
	a.menuIntent = ui.MenuNone
	a.gameMenu.CharSelect = a.screen != screenWorld
	a.gameMenu.Open(ui.MenuMain)
	a.tooltip = nil
}

// Options is an ordinary window. It owns pointer gestures started inside it,
// while held movement, automatic travel and gameplay outside keep running.
func (a *App) gameMenuControls(in *platform.Input, w, h int) (platform.Input, bool) {
	controls := *in
	bindingCapture := a.gameMenu.BindingCapture()
	keyboardCapture := a.gameMenu.DisplayPopupOpen() || bindingCapture
	modal := a.menuPending || a.menuConfirm != nil && a.menuConfirm.Visible
	width, height := a.gameMenu.Size()
	x, y := a.gameMenu.Origin(w, h)
	over := pointInside(in, x, y, width, height)
	v := a.wv
	if in.Pressed && over {
		v.uiLeft = -3
	}
	if in.RightPressed && over {
		v.uiRight = true
	}
	owned := v.uiLeft == -3 || v.uiRight || a.windowDrag.position == &a.gameMenu.Position
	cameraDrag := v.mouselook && in.RightDown && !in.RightPressed && !v.uiRight
	captured := owned || over && !cameraDrag && (in.Pressed || in.Clicked || in.MouseDown || in.RightPressed || in.RightDown || in.Wheel != 0)
	menuInput := *in
	if !captured && !modal {
		menuInput.Pressed, menuInput.Clicked, menuInput.MouseDown = false, false, false
		menuInput.RightPressed, menuInput.RightDown = false, false
		menuInput.Wheel = 0
	}
	a.updateGameMenu(&menuInput, w, h)
	if modal || a.menuPending || a.menuConfirm != nil && a.menuConfirm.Visible {
		return platform.Input{MouseX: in.MouseX, MouseY: in.MouseY, SuppressAutoRun: true}, true
	}
	if keyboardCapture || in.HasKey(platform.KeyEscape) || hasChar(in, 'o') {
		controls.Keys = nil
		controls.Chars = nil
		if bindingCapture {
			controls = chatWorldInput(controls)
		} else if keyboardCapture {
			controls.Space = false
			controls.Down = strings.Map(func(r rune) rune {
				if strings.ContainsRune("<>^v", r) {
					return -1
				}
				return r
			}, controls.Down)
		}
	}
	if captured {
		controls.Pressed, controls.Clicked, controls.MouseDown = false, false, false
		controls.RightPressed, controls.RightDown, controls.MiddlePressed = false, false, false
		controls.Wheel = 0
	}
	if in.Clicked || !in.MouseDown {
		if v.uiLeft == -3 {
			v.uiLeft = 0
		}
	}
	if !in.RightDown {
		v.uiRight = false
	}
	return controls, keyboardCapture || captured || in.HasKey(platform.KeyEscape) || hasChar(in, 'o')
}

func (a *App) updateGameMenu(in *platform.Input, w, h int) {
	if a.menuPending {
		if a.clock >= a.menuDeadline {
			a.backToLoginID(12082)
		}
		return
	}
	if a.menuConfirm.Visible {
		if a.menuConfirm.Update(in, w, h) == ui.MessageOK {
			if a.screen != screenWorld {
				if a.menuIntent == ui.MenuExit {
					a.Quit = true
				}
				a.menuOpen = false
				return
			}
			if a.world == nil {
				return
			}
			if err := a.world.Send(proto.LogoutPacket()); err != nil {
				a.backToLoginID(12083)
				return
			}
			a.menuPending, a.menuDeadline = true, a.clock+10
		}
		return
	}
	// Header dragging stays above every underlying window and owns release.
	width, height := a.gameMenu.Size()
	x, y := a.gameMenu.Origin(w, h)
	if a.windowDrag.position == &a.gameMenu.Position {
		a.updateWindowDrag(in, w, h)
		return
	}
	if !a.gameMenu.CharSelect && in.Pressed && in.MouseX >= x+8 && in.MouseX < x+width-30 && in.MouseY >= y+5 && in.MouseY < y+30 {
		a.windowDrag = windowDrag{position: &a.gameMenu.Position, offsetX: in.MouseX - x, offsetY: in.MouseY - y, width: width, height: height}
		return
	}
	if !a.gameMenu.BindingCapture() && hasChar(in, 'o') {
		in.NotifyWindowClosed()
		a.gameMenu.DiscardPage()
		a.applyClientSettings()
		a.menuOpen = false
		return
	}
	previousPage := a.gameMenu.Page
	action := a.gameMenu.Update(in, w, h)
	if previousPage != a.gameMenu.Page && a.gameMenu.Page == ui.MenuGraphics && a.cfg.DisplayModes != nil {
		a.gameMenu.SetDisplayModes(a.cfg.DisplayModes())
		if a.cfg.CurrentDisplayMode != nil {
			a.gameMenu.SetCurrentDisplayMode(a.cfg.CurrentDisplayMode())
		}
	}
	switch action {
	case ui.MenuClose:
		a.menuOpen = false
	case ui.MenuCharacters, ui.MenuExit:
		if action == ui.MenuCharacters && a.screen != screenWorld {
			a.menuOpen = false
			return
		}
		if a.screen == screenWorld {
			// The options window stays open during the countdown, as native.
			a.startRelog(action)
			return
		}
		a.menuIntent = action
		text := "Return to the character screen?"
		if action == ui.MenuExit {
			text = "Exit the game?"
		}
		a.menuConfirm.Open(text, true)
	case ui.MenuChanged:
		a.applyClientSettings()
	case ui.MenuSave:
		a.applyClientSettings()
		if a.applyDisplaySettings() {
			a.saveClientSettings()
		} else {
			a.gameMenu.Open(ui.MenuGraphics)
		}
	}
}

func (a *App) MouseButtonsSwapped() bool { return a.clientSettings().SwapMouse }

func (a *App) clientSettings() ui.ClientSettings {
	if a.gameMenu != nil {
		return a.gameMenu.Settings
	}
	return ui.DefaultClientSettings()
}

func (a *App) applyClientSettings() {
	if a.wv != nil && a.wv.self != nil {
		settings := a.clientSettings()
		if settings.HideCloak != a.appliedHideCloak || settings.HideHelmet != a.appliedHideHelmet {
			a.appliedHideCloak, a.appliedHideHelmet = settings.HideCloak, settings.HideHelmet
			a.refreshSelf(a.wv)
		}
	}
	if a.chatUI != nil {
		settings := a.clientSettings()
		a.chatUI.Rows = settings.ChatRows
		a.chatUI.Filters, a.chatUI.Transparent = settings.ChatFilters, settings.ChatTransparent
	}
	if a.sound != nil {
		s := a.clientSettings()
		a.sound.SetMix(s.Music, s.Effects, s.Ambient)
	}
	settings := a.clientSettings()
	if a.cfg.SetVSync != nil {
		a.cfg.SetVSync(settings.VSync)
	}
}

// settingsPath is the former settings.json, read once to migrate it.
func settingsPath() (string, error) {
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "shaiya-go", "settings.json"), err
}

func (a *App) loadClientSettings() {
	if !a.cfg.RememberLayout || a.gameMenu == nil {
		return
	}
	value, migrated, err := readClientSettings()
	if errors.Is(err, os.ErrNotExist) {
		// No CONFIG.INI yet: start from the defaults and write them.
		a.saveClientSettings()
		return
	}
	if err != nil {
		log.Printf("load settings: %v", err)
		return
	}
	if !value.Valid() {
		log.Print("load settings: invalid values")
		return
	}
	value.DisplayMode = platform.WindowMode(value.DisplayMode)
	if a.cfg.OverrideDisplay {
		value.DisplayMode, value.ScreenMode = platform.DisplayMode{}, platform.ScreenWindowed
	}
	a.gameMenu.Settings = value
	a.applyClientSettings()
	a.applyDisplaySettings()
	if migrated {
		a.saveClientSettings()
	}
}

// readClientSettings reads CONFIG.INI, or the former settings.json when the
// INI does not exist yet (migrated reports that case).
func readClientSettings() (value ui.ClientSettings, migrated bool, err error) {
	path, err := configINIPath()
	if err != nil {
		return value, false, err
	}
	data, err := os.ReadFile(path)
	if err == nil {
		value, err = decodeConfigINI(data)
		return value, false, err
	}
	if !errors.Is(err, os.ErrNotExist) {
		return value, false, err
	}
	legacy, e := settingsPath()
	if e != nil {
		return value, false, err
	}
	data, err = os.ReadFile(legacy)
	if err != nil {
		return value, false, err
	}
	value = ui.DefaultClientSettings()
	err = json.Unmarshal(data, &value)
	return value, true, err
}

func (a *App) saveClientSettings() {
	if !a.cfg.RememberLayout {
		return
	}
	path, err := configINIPath()
	if err == nil {
		value := a.clientSettings()
		if a.gameMenu != nil {
			value = a.gameMenu.SavedSettings()
		}
		var file *os.File
		file, err = os.CreateTemp(filepath.Dir(path), ".config-*")
		if err == nil {
			defer os.Remove(file.Name())
			_, err = file.Write(encodeConfigINI(value))
			closeErr := file.Close()
			if err == nil {
				err = closeErr
			}
			if err == nil {
				err = os.Rename(file.Name(), path)
			}
		}
	}
	if err != nil {
		log.Printf("save settings: %v", err)
	}
}

// gameMenuOwnsInput reports whether this frame's input belongs to the options
// window rather than to the screen behind it (character selection).
func (a *App) gameMenuOwnsInput(in *platform.Input, w, h int) bool {
	if a.menuPending || a.menuConfirm.Visible || a.gameMenu.DisplayPopupOpen() || a.gameMenu.BindingCapture() || a.windowDrag.position == &a.gameMenu.Position || hasChar(in, 'o') || in.HasKey(platform.KeyEscape) {
		return true
	}
	width, height := a.gameMenu.Size()
	x, y := a.gameMenu.Origin(w, h)
	return in.MouseX >= x && in.MouseX < x+width && in.MouseY >= y && in.MouseY < y+height
}

// FrameLimit is the player's frame cap in frames per second, 0 when unlimited.
func (a *App) FrameLimit() int {
	if a.clientSettings().FPSCap {
		return ui.FPSCapLimit
	}
	return 0
}
