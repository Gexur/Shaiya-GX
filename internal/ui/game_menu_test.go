package ui

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
)

func TestNativeOptionsMenuRoutesAllEightButtons(t *testing.T) {
	m, err := NewGameMenu(marketTextures{})
	if err != nil {
		t.Fatal(err)
	}
	for index := 0; index < 8; index++ {
		m.Open(MenuMain)
		x, y := m.Origin(1024, 768)
		in := platform.Input{MouseX: x + 70, MouseY: y + 80 + 32*index, Pressed: true, MouseDown: true}
		m.Update(&in, 1024, 768)
		in.Pressed, in.MouseDown, in.Clicked = false, false, true
		action := m.Update(&in, 1024, 768)
		if index < 6 && m.Page != MenuPage(index+1) {
			t.Fatal("wrong subpage", index, m.Page)
		}
		if index == 6 && action != MenuCharacters || index == 7 && action != MenuExit {
			t.Fatal("wrong session action", index, action)
		}
	}
}

func TestMenuSliderKeepsReleaseAndDoesNotUseWheel(t *testing.T) {
	m, err := NewGameMenu(marketTextures{})
	if err != nil {
		t.Fatal(err)
	}
	m.Open(MenuSound)
	x, y := m.Origin(1024, 768)
	before := m.Settings
	m.Update(&platform.Input{MouseX: x + 100, MouseY: y + 106, Wheel: -120}, 1024, 768)
	if m.Settings != before {
		t.Fatal("wheel changed volume")
	}
	m.Update(&platform.Input{MouseX: x + 34, MouseY: y + 106, Pressed: true, MouseDown: true}, 1024, 768)
	m.Update(&platform.Input{MouseX: x + 500, MouseY: y + 300, MouseDown: true}, 1024, 768)
	m.Update(&platform.Input{MouseX: x - 50, MouseY: y + 300, Clicked: true}, 1024, 768)
	if m.Settings.Music != 0 || m.dragSlider != -1 {
		t.Fatal("slider lost drag/release", m.Settings, m.dragSlider)
	}
}

func TestOptionsCancelRestoresPreviewAndOKCommits(t *testing.T) {
	m, err := NewGameMenu(marketTextures{})
	if err != nil {
		t.Fatal(err)
	}
	before := m.Settings
	m.Open(MenuSound)
	m.Settings.Music = 0
	if m.SavedSettings() != before {
		t.Fatal("draft leaked into saved settings")
	}
	x, y := m.Origin(1024, 768)
	m.Update(&platform.Input{MouseX: x + 180, MouseY: y + 367, Pressed: true, MouseDown: true}, 1024, 768)
	action := m.Update(&platform.Input{MouseX: x + 180, MouseY: y + 367, Clicked: true}, 1024, 768)
	if action != MenuChanged || m.Page != MenuMain || m.Settings != before {
		t.Fatal("cancel did not restore preview", action, m.Settings)
	}
	m.Open(MenuSound)
	m.Settings.Music = 0
	x, y = m.Origin(1024, 768)
	m.Update(&platform.Input{MouseX: x + 110, MouseY: y + 367, Pressed: true, MouseDown: true}, 1024, 768)
	action = m.Update(&platform.Input{MouseX: x + 110, MouseY: y + 367, Clicked: true}, 1024, 768)
	if action != MenuSave || m.Page != MenuMain || m.SavedSettings().Music != 0 {
		t.Fatal("OK did not commit", action, m.Settings)
	}
}

func TestGraphicsSlidersAndCancel(t *testing.T) {
	m, _ := NewGameMenu(marketTextures{})
	before := m.Settings
	m.Open(MenuGraphics)
	x, y := m.Origin(1024, 768)
	for i := 0; i < 4; i++ {
		m.Update(&platform.Input{MouseX: x + 35, MouseY: y + 184 + graphicsShift + 50*i, Pressed: true, MouseDown: true}, 1024, 768)
		m.Update(&platform.Input{MouseX: x + 35, MouseY: y + 184 + graphicsShift + 50*i, Clicked: true}, 1024, 768)
	}
	if m.Settings.Glow != 0 || m.Settings.Brightness != 0 || m.Settings.Details != 0 || m.Settings.VisualDistance != 0 {
		t.Fatal(m.Settings)
	}
	m.DiscardPage()
	if m.Settings != before {
		t.Fatal("graphics cancel lost saved values")
	}
}

func TestAmbientSliderPreviewCancelAndSave(t *testing.T) {
	m, err := NewGameMenu(marketTextures{})
	if err != nil {
		t.Fatal(err)
	}
	m.Open(MenuSound)
	x, y := m.Origin(1024, 768)
	m.Update(&platform.Input{MouseX: x + 35, MouseY: y + 206, Pressed: true, MouseDown: true}, 1024, 768)
	m.Update(&platform.Input{MouseX: x + 35, MouseY: y + 206, Clicked: true}, 1024, 768)
	if m.Settings.Ambient != 0 || m.Settings.Music != 1 || m.Settings.Effects != 1 {
		t.Fatal("ambient thumb changed another channel", m.Settings)
	}
	m.DiscardPage()
	if m.Settings.Ambient != 1 {
		t.Fatal("cancel did not restore ambient")
	}
	m.Open(MenuSound)
	m.Update(&platform.Input{MouseX: x + 127, MouseY: y + 206, Pressed: true, MouseDown: true}, 1024, 768)
	m.Update(&platform.Input{MouseX: x + 127, MouseY: y + 206, Clicked: true}, 1024, 768)
	if m.Settings.Ambient != .5 {
		t.Fatal("third slider is not interactive", m.Settings.Ambient)
	}
	m.Update(&platform.Input{MouseX: x + 120, MouseY: y + 374, Pressed: true, MouseDown: true}, 1024, 768)
	if action := m.Update(&platform.Input{MouseX: x + 120, MouseY: y + 374, Clicked: true}, 1024, 768); action != MenuSave || m.SavedSettings().Ambient != .5 {
		t.Fatal("ambient save failed", action)
	}
}

func TestCapeAndHelmetCheckmarksMeanVisible(t *testing.T) {
	m, _ := NewGameMenu(marketTextures{})
	m.Open(MenuGraphics)
	for _, c := range m.checks() {
		if c.value != &m.Settings.HideCloak && c.value != &m.Settings.HideHelmet {
			continue
		}
		if !m.checkSelected(c) || *c.value {
			t.Fatal("default visible equipment must be checked")
		}
		x, y := m.Origin(1024, 768)
		m.Update(&platform.Input{MouseX: x + c.x + 4, MouseY: y + c.y + 4, Pressed: true, MouseDown: true}, 1024, 768)
		m.Update(&platform.Input{MouseX: x + c.x + 4, MouseY: y + c.y + 4, Clicked: true}, 1024, 768)
		if m.checkSelected(c) || !*c.value {
			t.Fatal("unchecking must hide equipment")
		}
	}
	m.DiscardPage()
	if m.Settings.HideCloak || m.Settings.HideHelmet {
		t.Fatal("cancel retained hidden equipment")
	}
}

func TestHelpPageTabsEntriesAndScroll(t *testing.T) {
	m, err := NewGameMenu(marketTextures{})
	if err != nil {
		t.Fatal(err)
	}
	m.Open(MenuHelp)
	x, y := m.Origin(1024, 768)
	click := func(px, py int) {
		in := platform.Input{MouseX: x + px, MouseY: y + py, Pressed: true, MouseDown: true}
		m.Update(&in, 1024, 768)
		in.Pressed, in.MouseDown, in.Clicked = false, false, true
		m.Update(&in, 1024, 768)
	}
	if m.help.tab != 0 || m.help.entry != 0 {
		t.Fatal("help must open on Basic Play / Move")
	}
	click(110, 140) // Fight
	if m.help.entry != 1 {
		t.Fatalf("entry %d", m.help.entry)
	}
	click(215, 140) // Chat: two stacked pictures, 600 rows
	if m.help.entry != 3 || m.help.pageRows() != 600 {
		t.Fatalf("chat entry %d rows %d", m.help.entry, m.help.pageRows())
	}
	m.Update(&platform.Input{MouseX: x + 200, MouseY: y + 200, Wheel: -1}, 1024, 768)
	if m.help.offset == 0 {
		t.Fatal("the wheel did not scroll the chat page")
	}
	click(200, 70) // Play Guide tab
	if m.help.tab != 1 || m.help.entry != 0 || m.help.offset != 0 || m.help.pageRows() != 200 {
		t.Fatal("tab change did not reset the page")
	}
	click(310, 140) // Trade
	if m.help.entry != 3 {
		t.Fatalf("play guide entry %d", m.help.entry)
	}
}

func TestSoundOptionCheckboxes(t *testing.T) {
	m, err := NewGameMenu(marketTextures{})
	if err != nil {
		t.Fatal(err)
	}
	m.Open(MenuSound)
	x, y := m.Origin(1024, 768)
	click := func(px, py int) int {
		m.Update(&platform.Input{MouseX: x + px, MouseY: y + py, Pressed: true, MouseDown: true}, 1024, 768)
		return m.Update(&platform.Input{MouseX: x + px, MouseY: y + py, Clicked: true}, 1024, 768)
	}
	if click(38, 289) != MenuChanged || m.Settings.CharacterSound || !m.Settings.RiskSensor {
		t.Fatal("Character Sound checkbox did not toggle independently")
	}
	if click(38, 319) != MenuChanged || m.Settings.RiskSensor {
		t.Fatal("Risk Sensor checkbox did not toggle")
	}
	if click(132, 289) != MenuNone || m.Settings.RiskSensor || m.Settings.CharacterSound {
		t.Fatal("the removed NPC Sound area changed the settings")
	}
	if click(23, 368) != MenuChanged || !m.Settings.CharacterSound || !m.Settings.RiskSensor {
		t.Fatal("Reset did not restore the sound options")
	}
}

func TestGraphicsRendererSelectionSavesOnConfirmation(t *testing.T) {
	menu, _ := NewGameMenu(marketTextures{})
	menu.Open(MenuGraphics)
	x, y := menu.Origin(1024, 768)
	click := func(dx, dy int) int {
		menu.Update(&platform.Input{MouseX: x + dx, MouseY: y + dy, Pressed: true, MouseDown: true}, 1024, 768)
		return menu.Update(&platform.Input{MouseX: x + dx, MouseY: y + dy, Clicked: true}, 1024, 768)
	}
	choices := platform.RendererChoices()
	if !platform.RendererConfigurable {
		click(listButtonX+5, apiRowY+4)
		if menu.DisplayPopupOpen() {
			t.Fatal("Linux exposed a renderer selector")
		}
		return
	}
	for i, api := range choices[1:] {
		click(listButtonX+5, apiRowY+4)
		click(listPopupX+20, apiRowY+16+PlayerMenuTextInset+(i+1)*PlayerMenuRowHeight+4)
		if menu.Settings.Renderer != api || menu.SavedSettings().Renderer != platform.RendererAuto {
			t.Fatalf("render selection was not pending until confirmation: %v", menu.Settings.Renderer)
		}
	}
	if result := click(menu.ok.OffX+5, menu.ok.OffY+5); result != MenuSave || menu.SavedSettings().Renderer != choices[len(choices)-1] {
		t.Fatalf("confirm did not save the chosen API: result=%d renderer=%v", result, menu.SavedSettings().Renderer)
	}
}

func TestGraphicsFrameLimitAndVSyncSitUnderResolution(t *testing.T) {
	menu, _ := NewGameMenu(marketTextures{})
	menu.Open(MenuGraphics)
	x, y := menu.Origin(1024, 768)
	click := func(dx, dy int) int {
		menu.Update(&platform.Input{MouseX: x + dx, MouseY: y + dy, Pressed: true, MouseDown: true}, 1024, 768)
		return menu.Update(&platform.Input{MouseX: x + dx, MouseY: y + dy, Clicked: true}, 1024, 768)
	}
	if click(vsyncX+5, vsyncY+5) != MenuChanged || menu.Settings.VSync {
		t.Fatal("VSync checkbox did not toggle")
	}
	click(listButtonX+5, fpsRowY+4)
	if !menu.DisplayPopupOpen() {
		t.Fatal("frame limit list did not open")
	}
	if click(listPopupX+20, fpsRowY+16+PlayerMenuTextInset+2*PlayerMenuRowHeight+4) != MenuChanged || menu.Settings.FPSLimit != 60 || menu.DisplayPopupOpen() {
		t.Fatal("frame limit selection", menu.Settings.FPSLimit)
	}
}

func TestGraphicsDropdownsCloseOnLeaveAndSwitchDirectly(t *testing.T) {
	menu, _ := NewGameMenu(marketTextures{})
	menu.SetDisplayModes([]platform.DisplayMode{{Width: 800, Height: 600}, {Width: 1024, Height: 768}})
	menu.Open(MenuGraphics)
	x, y := menu.Origin(1024, 768)
	at := func(dx, dy int, press, release bool) {
		menu.Update(&platform.Input{MouseX: x + dx, MouseY: y + dy, Pressed: press, MouseDown: press, Clicked: release}, 1024, 768)
	}
	at(listBoxX+5, fpsRowY+4, true, false)
	at(listBoxX+5, fpsRowY+4, false, true)
	if !menu.fps.open {
		t.Fatal("value box press did not open the list")
	}
	at(displayButtonX+5, resolutionY, true, false)
	if menu.fps.open || !menu.displayOpen {
		t.Fatal("another trigger did not switch lists")
	}
	at(20, 400, false, false)
	if menu.DisplayPopupOpen() {
		t.Fatal("leaving the list kept it open")
	}
	if !platform.RendererConfigurable {
		return
	}
	at(listButtonX+5, apiRowY+4, true, false)
	at(listPopupX+20, apiRowY+16+PlayerMenuTextInset+PlayerMenuRowHeight+4, false, true)
	if menu.DisplayPopupOpen() || menu.Settings.Renderer != platform.RendererVulkan {
		t.Fatal("press, drag and release did not select", menu.Settings.Renderer)
	}
}
