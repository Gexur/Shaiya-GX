package ui

import (
	"slices"
	"strconv"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// Layout of the widened graphics page: Resolution and Graphics API on the
// left, VSync and the frame limit to their right. Keep in sync with
// .local/tools/project/patch_option_graphic.py.
const (
	graphicsWidth                  = 380
	graphicsInset                  = (graphicsWidth - 308) / 2
	graphicsShift                  = 24 // everything below the second Display row
	displayBoxX, displayPopupX     = 100, 98
	displayButtonX, displayButtonY = 165, 81
	apiBoxX, apiButtonX            = 100, 165
	vsyncX, vsyncY                 = 205, 85
	fpsBoxX, fpsBoxY               = 270, 111
	fpsPopupX, fpsButtonX          = 252, 335
	listButtonY, listPopupY        = 105, 127
)

var (
	fpsLimits = []int{0, 30, 60, 75, 90, 120, 144, 165, 240}
	renderers = []platform.RendererPreference{platform.RendererAuto, platform.RendererVulkan, platform.RendererOpenGL}
)

// listSelector is a drop-down of the second Display row.
type listSelector struct {
	button      Button
	popupX      int
	open        bool
	hover, held int
}

func newListSelector(arrow Button, buttonX, popupX int) listSelector {
	arrow.OffX, arrow.OffY = buttonX, listButtonY
	return listSelector{button: arrow, popupX: popupX, hover: -1, held: -1}
}

func (l *listSelector) reset() { l.open, l.button.held, l.hover, l.held = false, false, -1, -1 }

// update returns the chosen row, or -1, and whether the list owns the input.
func (l *listSelector) update(in *platform.Input, x, y, rows, current int) (int, bool) {
	if l.button.Update(in) {
		l.open, l.held, l.hover = !l.open, -1, current
		return -1, true
	}
	if !l.open {
		return -1, false
	}
	choose := func(row int) (int, bool) {
		l.open, l.held = false, -1
		return row, true
	}
	if in.HasKey(platform.KeyEscape) {
		l.open = false
		return -1, true
	}
	if in.HasKey(platform.KeyUp) {
		l.hover = max(0, l.hover-1)
	}
	if in.HasKey(platform.KeyDown) {
		l.hover = min(rows-1, l.hover+1)
	}
	if in.HasKey(platform.KeyEnter) && l.hover >= 0 {
		return choose(l.hover)
	}
	row := PlayerMenuRowAt(in.MouseX, in.MouseY, x+l.popupX, y+listPopupY, 110, rows)
	if row >= 0 {
		l.hover = row
	}
	if in.Pressed {
		l.held = row
		if row < 0 {
			l.open = false
		}
	}
	if in.Clicked {
		if row >= 0 && l.held == row {
			return choose(row)
		}
		l.held = -1
	}
	return -1, true // the drop-down owns input until dismissed
}

// validFPSLimit also accepts hand-edited CONFIG.INI values.
func validFPSLimit(v int) bool { return v == 0 || v >= 20 && v <= 1000 }

func fpsLimitLabel(v int) string {
	if v == 0 {
		return Tr(12399)
	}
	return strconv.Itoa(v)
}

func (m *GameMenu) updateGraphicsLists(in *platform.Input, x, y int) (bool, int) {
	s := &m.Settings
	if !m.fps.open {
		row, owned := m.api.update(in, x, y, len(renderers), slices.Index(renderers, s.Renderer))
		if owned {
			m.displayOpen, m.fps.open = false, false
			if row >= 0 && s.Renderer != renderers[row] {
				s.Renderer = renderers[row]
				return true, MenuChanged
			}
			return true, MenuNone
		}
	}
	row, owned := m.fps.update(in, x, y, len(fpsLimits), slices.Index(fpsLimits, s.FPSLimit))
	if !owned {
		return false, MenuNone
	}
	m.displayOpen, m.api.open = false, false
	if row >= 0 && s.FPSLimit != fpsLimits[row] {
		s.FPSLimit = fpsLimits[row]
		return true, MenuChanged
	}
	return true, MenuNone
}

func (m *GameMenu) drawGraphicsLists(s render.QuadDrawer, f *Font, solid *render.Texture, x, y int) {
	if m.Page != MenuGraphics || solid == nil {
		return
	}
	draw := func(l *listSelector, labels []string) {
		if l.open {
			m.displayPopup.Draw(s, f, solid, x+l.popupX, y+listPopupY, 110, labels, l.hover)
		}
	}
	apis := make([]string, len(renderers))
	for i, r := range renderers {
		apis[i] = r.Label()
	}
	limits := make([]string, len(fpsLimits))
	for i, v := range fpsLimits {
		limits[i] = fpsLimitLabel(v)
	}
	draw(&m.api, apis)
	draw(&m.fps, limits)
}
