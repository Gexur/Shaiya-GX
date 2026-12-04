package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// itemCount is the icon label quantity, not the owned or transferable amount.
// Stackability comes from Item.SData, never from the current stack size.
func (a *App) itemCount(kind, id uint8, count uint16) uint16 {
	if d := a.itemsItem(kind, id); d != nil && d.Count > 1 {
		return count
	}
	return 0
}

func (a *App) itemCountTip() *render.Texture {
	if a.assets == nil {
		return nil
	}
	return a.assets.Texture("interface/common/tipbox.png")
}

func (a *App) drawItemCount(x, y, size int, count uint16) {
	ui.DrawItemCount(a.sprites, a.font, a.itemCountTip(), x, y, size, count)
}
