package app

import (
	"fmt"
	"strconv"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

func (a *App) drawPersonalMarket(w, h int) {
	if !a.personalMarketOpen() {
		return
	}
	if a.state.ShopView.Open {
		a.drawPersonalMarketBuyer(w, h)
		return
	}
	v, p := &a.personalMarket, a.personalMarketUI
	s, b := &a.state.MyShop, &a.state.ShopView
	title := v.title.Text
	if b.Open {
		if e := a.state.Entities[b.Seller]; e != nil {
			title = e.ShopTitle
		}
	} else if s.Phase == proto.MyShopSelling {
		title = a.state.Self.ShopTitle
	} else if v.editing {
		title += "|"
	} else if title == "" {
		title = a.tr(12257)
	}
	var items [proto.MyShopSlots]proto.InventoryItem
	var prices [proto.MyShopSlots]uint32
	for i := range items {
		if b.Open && b.Present[i] {
			items[i], prices[i] = b.Items[i].Item, b.Items[i].Price
		} else if !b.Open && s.Slots[i].Used {
			entry := s.Slots[i]
			items[i], prices[i] = a.state.Inventory[[2]uint8{entry.Bag, entry.Slot}], entry.Price
		}
	}
	x, y := p.Origin(w, h)
	a.clearTooltipUnderPanel(x, y, ui.PersonalMarketWidth, ui.PersonalMarketHeight)
	p.Draw(a.sprites, a.font, w, h, title, s.Phase == proto.MyShopSelling, false, v.pending != 0)
	hover := ui.PersonalMarketCellAt(a.lastMouseX-x, a.lastMouseY-y)
	for i, it := range items {
		if it.Type == 0 {
			continue
		}
		def := a.itemsItem(it.Type, it.TypeID)
		if def == nil {
			continue
		}
		cx, cy := ui.PersonalMarketCell(i)
		a.drawItemIcon(def, x+cx, y+cy, 32, white, &it)
		if count := a.itemCount(it.Type, it.TypeID, it.Count); count > 1 {
			text := strconv.Itoa(int(count))
			a.font.Draw(a.sprites, text, x+cx+31-a.font.Width(text), y+cy+18, white, 32)
		}
		if hover == i && !v.modal() && !a.inventory.dragging {
			price := fmt.Sprintf("Market:5219|%d|%d|", def.BuyPrice, uint64(prices[i])*uint64(it.Count))
			a.drawItemDetails(def, &it, it.Count, x+ui.PersonalMarketWidth+5, y+cy, w, h, price)
		}
	}
}

func (a *App) drawPersonalMarketModal(w, h int) {
	if !a.personalMarketOpen() {
		return
	}
	d := a.personalMarket.dialog
	switch d.op {
	case proto.MyShopBuy:
		a.tooltip = nil
		if a.personalMarket.confirming {
			a.marketConfirm.Draw(a.sprites, a.font, w, h)
			return
		}
		q := a.quantityUI
		q.Draw(a.sprites, a.font)
	case proto.MyShopAdd, proto.MyShopPrice:
		a.tooltip = nil
		m := a.marketPrice
		m.Draw(a.sprites, a.font)
	}
}

func (a *App) drawPersonalMarketSigns(w, h int) {
	if len(a.state.ShopSigns) == 0 || a.wv == nil || a.scene3d == nil {
		return
	}
	f := a.chatFont()
	vp := a.scene3d.View.Mul(a.scene3d.Proj)
	for id, title := range a.state.ShopSigns {
		pos, offset, ok := a.personalMarketSignAnchor(id)
		if !ok || pos.Sub(a.wv.pos).Len() > 50 {
			continue
		}
		x, y, _, ok := projectLabel(pos, vp, w, h)
		if !ok || a.mapHides(pos) {
			continue
		}
		// 0x44c16e -> 0x41c5c0: the text starts 40 px above the name anchor,
		// inside a box 10 px larger on each side and 30 px tall.
		textWidth := min(292, f.Width(title))
		textX, textY := x-textWidth/2, y-offset-40
		left, top, width, height := textX-10, textY-10, textWidth+20, 30
		if a.scene3d.OccludedLabel(pos, left, top, width, height, w, h) {
			continue
		}
		a.sprites.Draw(a.white, float32(left), float32(top), float32(width), float32(height), 0, 0, 1, 1, [4]float32{29.0 / 255, 31.0 / 255, 36.0 / 255, 154.0 / 255}) // 0x44c186: 9a1d1f24
		f.Draw(a.sprites, title, textX, textY, ui.RGBColor(0xccff66), textWidth)                                                                                       // 0x44c181: ffccff66
	}
}

// personalMarketSignAnchor is the seller's name anchor (0x44c16e uses the
// projected name position).
func (a *App) personalMarketSignAnchor(id uint32) (render.V3, int, bool) {
	if id == a.state.SelfID {
		slot, ok := a.selfSlot()
		if !ok || a.wv.self == nil {
			return render.V3{}, 0, false
		}
		pos, offset := a.playerNameplateAnchor(id, a.wv.self, slot.Race, a.state.Self.Dead || a.state.Self.Sitting, a.state.Self.Vehicle)
		return pos, offset, true
	}
	actor, e := a.wv.actors[id], a.state.Entities[id]
	if actor == nil || actor.character == nil || e == nil {
		return render.V3{}, 0, false
	}
	pos, offset := a.playerNameplateAnchor(id, actor.character, actor.shape.Race, e.Dead || e.Sitting, e.Vehicle)
	return pos, offset, true
}

func (a *App) drawPersonalMarketBuyer(w, h int) {
	b, v, p := &a.state.ShopView, &a.personalMarket, a.personalMarketUI
	x, y := p.Origin(w, h)
	a.clearTooltipUnderPanel(x, y, ui.PersonalMarketWidth, ui.PersonalMarketHeight)
	title := ""
	if e := a.state.Entities[b.Seller]; e != nil {
		title = e.ShopTitle
	}
	// 0x4ec210: the seller's message in green, Cancel and close.
	p.Draw(a.sprites, a.font, w, h, title, true, true, v.pending != 0)
	hover := ui.PersonalMarketCellAt(a.lastMouseX-x, a.lastMouseY-y)
	for i := range proto.MyShopSlots {
		if !b.Present[i] {
			continue
		}
		it := b.Items[i].Item
		def := a.itemsItem(it.Type, it.TypeID)
		if def == nil {
			continue
		}
		cx, cy := ui.PersonalMarketCell(i)
		a.drawItemIcon(def, x+cx, y+cy, 32, white, &it)
		if count := a.itemCount(it.Type, it.TypeID, it.Count); count > 1 {
			text := strconv.Itoa(int(count))
			a.font.Draw(a.sprites, text, x+cx+31-a.font.Width(text), y+cy+18, white, 32)
		}
		if hover == i && v.held < 0 && !v.modal() {
			total := uint64(b.Items[i].Price) * uint64(it.Count)
			short := ""
			if uint64(a.state.Details.Money) < total {
				short = "short"
			}
			price := fmt.Sprintf("Market:5220|%d|%d|%s", def.BuyPrice, total, short)
			a.drawItemDetails(def, &it, it.Count, x+ui.PersonalMarketWidth+5, y+cy, w, h, price)
		}
	}
	// 0x4ec36e: the picked-up item follows the cursor.
	if v.held >= 0 && b.Present[v.held] {
		it := b.Items[v.held].Item
		if def := a.itemsItem(it.Type, it.TypeID); def != nil {
			a.drawItemIcon(def, a.lastMouseX-16, a.lastMouseY-16, 32, white, &it)
		}
	}
}
