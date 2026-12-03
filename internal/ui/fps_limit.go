package ui

import (
	"slices"
	"strconv"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// The graphics page's second Display row: VSync and the frame limit. Keep in
// sync with .local/tools/project/patch_option_graphic.py.
const (
	graphicsShift          = 24 // everything below the Display row moved down
	vsyncX, vsyncY         = 17, 109
	fpsBoxX, fpsBoxY       = 160, 111
	fpsButtonX, fpsButtonY = 225, 105
	fpsPopupY              = 127
)

var fpsLimits = []int{0, 30, 60, 75, 90, 120, 144, 165, 240}

// fpsSelector is the drop-down of the frame limit.
type fpsSelector struct {
	button      Button
	open        bool
	hover, held int
}

func (f *fpsSelector) reset() { f.open, f.button.held, f.hover, f.held = false, false, -1, -1 }

// validFPSLimit also accepts hand-edited CONFIG.INI values.
func validFPSLimit(v int) bool { return v == 0 || v >= 20 && v <= 1000 }

func fpsLimitLabel(v int) string {
	if v == 0 {
		return Tr(12399)
	}
	return strconv.Itoa(v)
}

func (m *GameMenu) updateFPSLimit(in *platform.Input, x, y int) (bool, int) {
	f := &m.fps
	if f.button.Update(in) {
		f.open, f.held = !f.open, -1
		f.hover = slices.Index(fpsLimits, m.Settings.FPSLimit)
		m.displayOpen = false
		return true, MenuNone
	}
	if !f.open {
		return false, MenuNone
	}
	choose := func(row int) (bool, int) {
		f.open, f.held = false, -1
		if m.Settings.FPSLimit == fpsLimits[row] {
			return true, MenuNone
		}
		m.Settings.FPSLimit = fpsLimits[row]
		return true, MenuChanged
	}
	if in.HasKey(platform.KeyEscape) {
		f.open = false
		return true, MenuNone
	}
	if in.HasKey(platform.KeyUp) {
		f.hover = max(0, f.hover-1)
	}
	if in.HasKey(platform.KeyDown) {
		f.hover = min(len(fpsLimits)-1, f.hover+1)
	}
	if in.HasKey(platform.KeyEnter) && f.hover >= 0 {
		return choose(f.hover)
	}
	row := PlayerMenuRowAt(in.MouseX, in.MouseY, x+fpsBoxX, y+fpsPopupY, 110, len(fpsLimits))
	if row >= 0 {
		f.hover = row
	}
	if in.Pressed {
		f.held = row
		if row < 0 {
			f.open = false
		}
	}
	if in.Clicked {
		if row >= 0 && f.held == row {
			return choose(row)
		}
		f.held = -1
	}
	return true, MenuNone // the drop-down owns input until dismissed
}

func (m *GameMenu) drawFPSLimit(s render.QuadDrawer, font *Font, solid *render.Texture, x, y int) {
	if m.Page != MenuGraphics || !m.fps.open || solid == nil {
		return
	}
	labels := make([]string, len(fpsLimits))
	for i, v := range fpsLimits {
		labels[i] = fpsLimitLabel(v)
	}
	m.displayPopup.Draw(s, font, solid, x+fpsBoxX, y+fpsPopupY, 110, labels, m.fps.hover)
}
