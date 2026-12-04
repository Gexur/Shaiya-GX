package ui

import (
	"fmt"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// ItemCountFill is the translucent black tint (0xD0000000) for item stack count badges.
var ItemCountFill = [4]float32{0, 0, 0, 208.0 / 255}

// DrawItemCount draws the 24x13 9-slice Common/TipBox badge at (x+9, y+16) and "%4d" white text on 32x32 icons.
func DrawItemCount(s render.QuadDrawer, f *Font, tip *render.Texture, x, y, size int, count uint16) {
	if count == 0 || f == nil || size != 32 {
		return
	}
	const bw, bh = 24, 13
	bx := x + 9
	by := y + 16
	if tip != nil {
		const corner = float32(4)
		xs := [4]float32{float32(bx), float32(bx) + corner, float32(bx+bw) - corner, float32(bx + bw)}
		ys := [4]float32{float32(by), float32(by) + corner, float32(by+bh) - corner, float32(by + bh)}
		uv := [4]float32{0, .125, .875, 1}
		for row := range 3 {
			for col := range 3 {
				s.Draw(tip, xs[col], ys[row], xs[col+1]-xs[col], ys[row+1]-ys[row], uv[col], uv[row], uv[col+1], uv[row+1], ItemCountFill)
			}
		}
	}
	f.Draw(s, fmt.Sprintf("%4d", count), bx, by, white, 0)
}
