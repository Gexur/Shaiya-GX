package ui

import (
	"slices"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// Layout of the Display panel: the screen mode below Resolution; VSync and the
// frame cap side by side to their right. Keep in sync with
// .local/tools/project/patch_option_graphic.py.
const (
	graphicsShift                  = 24 // everything below the Display panel
	resolutionY                    = 79
	displayBoxX, displayPopupX     = 70, 68
	displayButtonX, displayButtonY = 135, resolutionY - 6
	displayPopupY                  = resolutionY + 16
	vsyncX, vsyncY                 = 158, 77
	fpsCapX                        = 208
	screenRowY, displayErrorY      = 100, 121
)

// FPSCapLimit is the frame rate of the FPS Cap option.
const FPSCapLimit = 120

var screenModes = []platform.ScreenMode{platform.ScreenWindowed, platform.ScreenBorderless, platform.ScreenFullscreen}

// listSelector is a drop-down of one Display row.
type listSelector struct {
	button      Button
	popupX      int
	popupY      int
	open        bool
	hover, held int
}

func newListSelector(arrow Button, rowY int) listSelector {
	arrow.OffX, arrow.OffY = displayButtonX, rowY-6
	return listSelector{button: arrow, popupX: displayPopupX, popupY: rowY + 16, hover: -1, held: -1}
}

func (l *listSelector) reset() { l.open, l.button.held, l.hover, l.held = false, false, -1, -1 }

// update runs the open list and returns the chosen row, or -1.
func (l *listSelector) update(in *platform.Input, x, y, rows int) int {
	if in.HasKey(platform.KeyUp) {
		l.hover = max(0, l.hover-1)
	}
	if in.HasKey(platform.KeyDown) {
		l.hover = min(rows-1, l.hover+1)
	}
	row := PlayerMenuRowAt(in.MouseX, in.MouseY, x+l.popupX, y+l.popupY, 110, rows)
	if row >= 0 {
		l.hover = row
	}
	if in.HasKey(platform.KeyEnter) {
		row = l.hover
	} else if !in.Clicked {
		row = -1
	}
	if row >= 0 {
		l.open = false
	}
	return row
}

// dropdownHighlight marks the option under the pointer.
var dropdownHighlight = RGBColor(0x00ff00)

// dropdownSlack is how far the pointer may stray before an open list closes.
const dropdownSlack = 10

type menuRect struct{ x0, y0, x1, y1 int }

func (r menuRect) contains(px, py int) bool {
	return px >= r.x0 && px < r.x1 && py >= r.y0 && py < r.y1
}

func (r menuRect) around(o menuRect) menuRect {
	return menuRect{min(r.x0, o.x0) - dropdownSlack, min(r.y0, o.y0) - dropdownSlack, max(r.x1, o.x1) + dropdownSlack, max(r.y1, o.y1) + dropdownSlack}
}

const (
	dropResolution = iota
	dropScreen
	dropCount
)

// dropRects are a list's trigger (value box and arrow) and its popup.
func (m *GameMenu) dropRects(i, x, y int) (menuRect, menuRect) {
	box, top, popupX, popupY, rows := displayBoxX, displayButtonY, displayPopupX, displayPopupY, m.displayRows()
	switch i {
	case dropScreen:
		top, popupY, rows = m.screen.button.OffY, m.screen.popupY, len(screenModes)
	}
	end := displayButtonX
	return menuRect{x + box, y + top, x + end + 20, y + top + 20},
		menuRect{x + popupX, y + popupY, x + popupX + 110, y + popupY + rows*PlayerMenuRowHeight + 32}
}

func (m *GameMenu) openDropdown() int {
	switch {
	case m.displayOpen:
		return dropResolution
	case m.screen.open:
		return dropScreen
	}
	return -1
}

func (m *GameMenu) closeDropdowns() {
	m.displayOpen, m.screen.open = false, false
	m.displayHeld = -1
	m.displayScroll.dragging = false
}

func (m *GameMenu) showDropdown(i int) {
	m.closeDropdowns()
	switch i {
	case dropResolution:
		m.displayOpen, m.displayHover = true, -1
		m.displayOffset = max(0, min(max(0, len(m.DisplayModes)-m.displayRows()), m.displaySelected()-m.displayRows()+1))
	case dropScreen:
		m.screen.open, m.screen.hover = true, slices.Index(screenModes, m.Settings.ScreenMode)
	}
}

// updateDropdowns opens on press, selects on release and closes as soon as the
// pointer leaves. It reports whether the lists own this frame's input.
func (m *GameMenu) updateDropdowns(in *platform.Input, x, y int) (bool, int) {
	for _, b := range []*Button{&m.displayButton, &m.screen.button} {
		b.Update(in) // hover and pressed art
	}
	open := m.openDropdown()
	var trigger, popup menuRect
	if open >= 0 {
		trigger, popup = m.dropRects(open, x, y)
	}
	if in.Pressed && !(open >= 0 && popup.contains(in.MouseX, in.MouseY)) {
		for i := range dropCount {
			if i == dropResolution && m.displayButton.Disabled {
				continue
			}
			if r, _ := m.dropRects(i, x, y); r.contains(in.MouseX, in.MouseY) {
				if i == open {
					m.closeDropdowns()
				} else {
					m.showDropdown(i)
				}
				return true, MenuNone
			}
		}
	}
	if open < 0 {
		return false, MenuNone
	}
	if in.HasKey(platform.KeyEscape) {
		m.closeDropdowns()
		return true, MenuNone
	}
	scrolling := open == dropResolution && (m.displayScroll.dragging || m.displayScroll.arrows[0].held || m.displayScroll.arrows[1].held)
	if len(in.Keys) == 0 && !scrolling && !trigger.around(popup).contains(in.MouseX, in.MouseY) {
		m.closeDropdowns()
		return in.Pressed || in.Clicked, MenuNone
	}
	s := &m.Settings
	switch open {
	case dropResolution:
		return true, m.updateDisplayList(in, x, y)
	case dropScreen:
		if row := m.screen.update(in, x, y, len(screenModes)); row >= 0 && s.ScreenMode != screenModes[row] {
			s.ScreenMode, m.DisplayError = screenModes[row], ""
			return true, MenuChanged
		}
	}
	return true, MenuNone // the open list owns pointer and navigation
}

func (m *GameMenu) drawGraphicsLists(s render.QuadDrawer, f *Font, solid *render.Texture, x, y int) {
	if m.Page != MenuGraphics || solid == nil {
		return
	}
	draw := func(l *listSelector, labels []string) {
		if l.open {
			m.displayPopup.draw(s, f, solid, x+l.popupX, y+l.popupY, 110, labels, l.hover, dropdownHighlight)
		}
	}
	screens := make([]string, len(screenModes))
	for i, v := range screenModes {
		screens[i] = screenModeLabel(v)
	}
	draw(&m.screen, screens)
}
