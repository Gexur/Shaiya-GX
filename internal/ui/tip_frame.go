package ui

import "github.com/Spelunkern/Shaiya-GX/internal/render"

// Colours of the item tooltip frame. Every plain tip-style panel (item and
// skill tooltips, the player menu, the party list) shares them so their
// borders match.
var (
	TipFill         = [4]float32{29.0 / 255, 31.0 / 255, 36.0 / 255, 205.0 / 255}
	TipBorder       = [4]float32{143.0 / 255, 136.0 / 255, 115.0 / 255, 1}
	TipBorderActive = [4]float32{1, 220.0 / 255, 100.0 / 255, 1}
)

// DrawTipFrame draws the item tooltip panel: a translucent dark fill with a
// one-pixel border inset by one pixel. scale shrinks tooltips on small views.
func DrawTipFrame(s render.QuadDrawer, solid *render.Texture, x, y, w, h, scale float32, fill, border [4]float32) {
	rect := func(dx, dy, rw, rh float32, c [4]float32) {
		s.Draw(solid, x+dx*scale, y+dy*scale, rw*scale, rh*scale, 0, 0, 1, 1, c)
	}
	rect(0, 0, w, h, fill)
	rect(1, 1, w-2, 1, border)
	rect(1, h-2, w-2, 1, border)
	rect(1, 1, 1, h-2, border)
	rect(w-2, 1, 1, h-2, border)
}

// DrawTipBox draws the original tooltip box (0x50ff10): eight 4px pieces of
// the 16px TipBox texture around the fill. Width and height are outer sizes.
func DrawTipBox(s render.QuadDrawer, tex, solid *render.Texture, x, y, w, h, scale float32) {
	s.Draw(solid, x+4*scale, y+4*scale, (w-8)*scale, (h-8)*scale, 0, 0, 1, 1, TipFill)
	if tex == nil {
		return
	}
	piece := func(dx, dy, pw, ph, col, row float32) {
		u0, v0, u1, v1 := col/4, row/4, (col+1)/4, (row+1)/4
		// Stretched edges sample their cell's middle: filtering must not pull
		// in the white transparent texels around it.
		if pw > 4 {
			u0, u1 = (col+.5)/4, (col+.5)/4
		}
		if ph > 4 {
			v0, v1 = (row+.5)/4, (row+.5)/4
		}
		s.Draw(tex, x+dx*scale, y+dy*scale, pw*scale, ph*scale, u0, v0, u1, v1, [4]float32{1, 1, 1, 1})
	}
	piece(0, 0, 4, 4, 0, 0)
	piece(4, 0, w-8, 4, 1, 0)
	piece(w-4, 0, 4, 4, 2, 0)
	piece(0, 4, 4, h-8, 1, 1)
	piece(w-4, 4, 4, h-8, 3, 1)
	piece(0, h-4, 4, 4, 0, 1)
	piece(4, h-4, w-8, 4, 3, 0)
	piece(w-4, h-4, 4, 4, 2, 1)
}
