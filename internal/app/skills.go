package app

import (
	"fmt"
	"github.com/Spelunkern/Shaiya-GX/internal/itemtype"
	"log"
	"math"
	"sort"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/potential"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/skillchance"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

type skillsView struct {
	lastSkillID         uint16
	lastSkillAt         float64
	lastActionAt        float64
	actionFloor         float64 // the last skill clip: the next action waits for it to end
	actionKnown         bool
	queuedSkill         *queuedSkill
	open, pending       bool
	drag                shortcutDrag
	assignMode, editing bool
	assign              *proto.QuickSlot
	cooldowns           map[uint16]float64
	cooldownTotal       map[uint16]float64 // full-bar seconds the server set for a running timer
	pressedUntil        [ui.TotalActionSlots]float64
	heldActions         uint32
	offset              int
	category            uint8
	deadline            float64
}

func (a *App) loadSkills() {
	if a.skillDefs != nil {
		return
	}
	a.skillDefs = map[sdata.SkillKey]sdata.Skill{}
	b, err := a.arc.ReadFile("Character/Skill.SData")
	if err == nil {
		var defs map[sdata.SkillKey]sdata.Skill
		defs, err = sdata.ParseSkills(b)
		if err == nil {
			for key := range defs {
				if sdata.RetiredPlayerSkill(key.ID) {
					delete(defs, key)
				}
			}
			normalizePotentials(defs)
			sdata.NormalizePercentageSkills(defs, false)
			refreshSkillTooltips(defs, false)
			normalizeCombatSkillDescriptions(defs)
			a.skillDefs = defs
		}
	}
	if err != nil {
		log.Printf("Skill.SData: %v", err)
	}
}

// Correct legacy descriptions that promise a different combat chance from
// the current numbers. The duration and abilities come from the skill record.
func normalizeCombatSkillDescriptions(defs map[sdata.SkillKey]sdata.Skill) {
	const potentialNimble, bigCoup, evasion = 26, 136, 189
	for key, d := range defs {
		if key.Level == 0 || d.KeepSeconds() == 0 {
			continue
		}
		switch key.ID {
		case potentialNimble:
			if !potential.Is(d.Effect, d.Detail) || d.AbilityType != [3]uint8{28, 18, 20} {
				continue
			}
			d.Description = fmt.Sprintf("Below %d%% HP, adds %d magic resistance, %d percentage points of critical chance and %d of melee accuracy for %d seconds. Can trigger once every %d seconds.",
				d.LimitHP, d.AbilityValue[0], skillchance.Modifier(18, int32(d.AbilityValue[1])), skillchance.Modifier(20, int32(d.AbilityValue[2])), d.KeepSeconds(), d.ResetTime)
		case bigCoup, evasion:
			stat, melee, ranged := "accuracy", uint8(20), uint8(21)
			prefix := ""
			if key.ID == evasion {
				stat, melee, ranged = "evasion", 29, 30
				prefix = "Spends remaining SP and MP. "
			}
			if d.AbilityType != [3]uint8{melee, ranged} {
				continue
			}
			d.Description = fmt.Sprintf("%sAdds %d percentage points of melee %s and %d of ranged %s for %d seconds.", prefix,
				skillchance.Modifier(melee, int32(d.AbilityValue[0])), stat, skillchance.Modifier(ranged, int32(d.AbilityValue[1])), stat, d.KeepSeconds())
		default:
			continue
		}
		defs[key] = d
	}
}

// normalizePotentials fills in the duration and reuse the data leaves at zero.
func normalizePotentials(defs map[sdata.SkillKey]sdata.Skill) {
	for key, d := range defs {
		if potential.Is(d.Effect, d.Detail) {
			d.KeepTime, d.ResetTime = potential.KeepSeconds, potential.ReuseSeconds
			defs[key] = d
		}
	}
}

// skillDraggable: active skills and Potentials may be dropped on an action bar.
func skillDraggable(d sdata.Skill) bool { return d.Effect != 0 || potential.Is(d.Effect, d.Detail) }

func (a *App) availableSkills() []sdata.SkillKey {
	a.loadSkills()
	var own proto.CharacterSlot
	for _, c := range a.state.Slots {
		if c.ID == a.state.SelfID {
			own = c
		}
	}
	level := own.Level
	if slot, ok := a.selfSlot(); ok {
		level = slot.Level
	}
	learned := map[uint16]uint8{}
	for _, k := range a.state.Skills {
		learned[k.ID] = max(learned[k.ID], k.Level)
	}
	var keys []sdata.SkillKey
	for key, d := range a.skillDefs {
		// Only the skills the character's level has unlocked are listed, as in
		// the original window; the rest appear as the level rises.
		if key.Level != learned[key.ID]+1 || key.Level > 3 || d.Show == 0 || own.Class >= 6 || d.Classes[own.Class] == 0 || d.RequiredLevel > level {
			continue
		}
		// Presentation filter from EnableLearnSkill/Rapture; server validates requests.
		country := d.Country
		allowed := country > 5 || country == 0 && own.Race == 0 || country == 1 && own.Race == 1 || country == 2 && own.Race < 2 || country == 3 && own.Race == 3 || country == 4 && own.Race == 2 || country == 5 && own.Race >= 2
		if !allowed {
			continue
		}
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].ID < keys[j].ID })
	return keys
}

// skillBar uses server assignments when present; otherwise the first ten
// active learned skills are a temporary, deterministic bar.
func (a *App) skillBar() [ui.TotalActionSlots]*proto.LearnedSkill {
	a.loadSkills()
	var bar [ui.TotalActionSlots]*proto.LearnedSkill
	for _, q := range a.state.QuickSlots {
		if q.Bar < ui.ActionPages && q.Slot < ui.ActionSlots && q.Bag == 100 {
			if k, ok := a.state.Skills[uint8(q.Number)]; ok && q.Number < 256 && !sdata.RetiredPlayerSkill(k.ID) {
				cp := k
				bar[int(q.Bar)*ui.ActionSlots+int(q.Slot)] = &cp
			}
		}
	}
	if a.state.SkillBarReady || len(a.state.QuickSlots) > 0 {
		return bar
	}
	numbers := make([]int, 0, len(a.state.Skills))
	for n := range a.state.Skills {
		numbers = append(numbers, int(n))
	}
	sort.Ints(numbers)
	i := 0
	for _, n := range numbers {
		k := a.state.Skills[uint8(n)]
		if sdata.RetiredPlayerSkill(k.ID) {
			continue
		}
		if d, ok := a.skillDefs[sdata.SkillKey{ID: k.ID, Level: k.Level}]; ok && d.Effect == 0 {
			continue
		}
		cp := k
		bar[i] = &cp
		i++
		if i == ui.ActionSlots {
			break
		}
	}
	return bar
}

func (a *App) updateSkills(in *platform.Input, w, h int) bool {
	v := &a.skills
	if a.learnConfirm != nil && a.learnConfirm.Visible {
		if result := a.learnConfirm.Update(in, w, h); result != ui.MessageNone && result == ui.MessageOK {
			a.sendLearnSkill(a.learnKey)
		}
		return true
	}
	if a.updateGuildPoints(in) {
		return true
	}
	for _, r := range in.Chars {
		if r == 'k' || r == 'K' {
			a.toggleSkills(in.Shift)
			return true
		}
	}
	x, y := a.skillBook.Origin(w, h)
	captured := v.open && panelPointer(in, x, y, ui.SkillBookWidth, ui.SkillBookHeight)
	if captured {
		a.actionBar.Hover = -1
	}
	if !captured && a.updateActions(in, w, h) {
		return true
	}
	if !v.open {
		return false
	}
	if in.CloseOnEscape() {
		v.open = false
		v.assign = nil
		return true
	}
	keys := a.visibleSkills()
	if in.Pressed {
		if row, ok := ui.SkillBookHit(in.MouseX-x, in.MouseY-y); ok && v.offset+row < len(keys) {
			if k, ok := a.learnedSkill(keys[v.offset+row].ID); ok && skillDraggable(a.skillDefs[sdata.SkillKey{ID: k.ID, Level: k.Level}]) {
				v.drag = shortcutDrag{tracking: true, x: in.MouseX, y: in.MouseY, from: -1, reference: proto.QuickSlot{Bag: 100, Number: uint16(k.Number)}, skill: k}
			}
		}
	}
	enabled := a.learnableRows(keys)
	action := a.skillBook.Update(in, w, h, int(v.category), v.offset, len(keys), enabled)
	if action.Close {
		v.open = false
		v.assign = nil
		return true
	}
	if uint8(action.Category) != v.category {
		v.assign = nil
	}
	v.category, v.offset = uint8(action.Category), action.Offset
	if a.state.Self.Dead || v.pending {
		return captured
	}
	if v.assignMode && action.Select >= 0 {
		index := v.offset + action.Select
		if index < len(keys) {
			key := keys[index]
			for _, k := range a.state.Skills {
				if k.ID == key.ID {
					v.assign = &proto.QuickSlot{Bag: 100, Number: uint16(k.Number)}
					break
				}
			}
		}
	} else if action.Learn < 0 && action.Select >= 0 && v.offset+action.Select < len(keys) {
		if k, ok := a.learnedSkill(keys[v.offset+action.Select].ID); ok && a.skillDefs[sdata.SkillKey{ID: k.ID, Level: k.Level}].Effect != 0 && a.world != nil {
			if packet := a.learnedSkillPacket(k); packet != nil && !a.approachSkillPacket(packet) && a.prepareSkillMovement(packet) {
				if err := a.world.Send(packet); err != nil {
					a.backToLoginID(12190)
					return true
				}
				a.requestedSkillPresentation(packet)
			}
		}
	} else if action.Learn >= 0 {
		index := v.offset + action.Learn
		if index < len(keys) && a.canLearn(keys[index]) {
			key := keys[index]
			if a.clientSettings().WarningMsg && a.learnConfirm != nil {
				// Warning Msg (0x502682): ask SysMsg 10086 before spending the point.
				a.learnKey = key
				a.learnConfirm.Open(a.tr(10086), true)
				return true
			}
			if !a.sendLearnSkill(key) {
				return true
			}
		}
	}

	return captured
}

// sendLearnSkill asks the server to learn a skill; false after a failed send.
func (a *App) sendLearnSkill(key sdata.SkillKey) bool {
	if a.world == nil {
		return false
	}
	if err := a.world.Send(proto.LearnSkillPacket(key.ID, key.Level)); err != nil {
		a.backToLoginID(320)
		return false
	}
	a.skills.pending, a.skills.deadline = true, a.clock+10
	return true
}

func (a *App) updateActions(in *platform.Input, w, h int) bool {
	a.skills.heldActions = in.ActionHeld
	if a.state.Self.Dead {
		return false
	}
	pointer := *in
	if a.barCovered(in, w, h) {
		pointer.MouseX, pointer.MouseY = -10000, -10000
		pointer.Pressed, pointer.Clicked, pointer.MouseDown = false, false, false
		pointer.RightPressed, pointer.RightDown = false, false
		pointer.Wheel = 0
	}
	click, captured := a.actionBar.Update(&pointer, w, h)
	handled := captured
	for _, index := range in.Actions {
		if slot := a.actionBar.VisibleIndex(index); index >= ui.ActionSlots && slot >= 0 {
			a.useAction(slot)
			handled = true
			if a.state == nil {
				return true
			}
		}
	}
	if click >= 0 {
		a.useAction(click)
		return true
	}
	keypad := in.KeypadChars
	for i, r := range in.Chars {
		if len(keypad) > 0 && r == rune(keypad[0]) {
			keypad = keypad[1:]
			continue
		}
		// A held key must not re-fire the slot: consumables would be sent
		// hundreds of times a second. Only the press edge uses it.
		if i < len(in.CharRepeats) && in.CharRepeats[i] {
			continue
		}
		index := int(r - '1')
		if r == '0' {
			index = 9
		}
		if index >= 0 && index < ui.ActionSlots {
			handled = true
			a.useAction(a.actionBar.VisibleIndex(index))
			if a.state == nil {
				return true
			}
		}
	}
	return handled
}

func (a *App) drawSkills(w, h int) {
	a.drawActionBar(w, h)
	if !a.skills.open {
		return
	}
	x, y := a.skillBook.Origin(w, h)
	a.clearTooltipUnderPanel(x, y, ui.SkillBookWidth, ui.SkillBookHeight)
	keys := a.visibleSkills()
	a.skills.offset = max(0, min(a.skills.offset, max(0, len(keys)-ui.SkillBookRows)))
	a.skillBook.Draw(a.sprites, a.font, w, h, int(a.skills.category), a.skills.offset, len(keys), a.state.Details.SkillPoint, a.learnableRows(keys), a.msg.Get(480))
	for row := 0; row < ui.SkillBookRows && a.skills.offset+row < len(keys); row++ {
		key := keys[a.skills.offset+row]
		d := a.skillDefs[key]
		cx, cy, _ := ui.SkillBookRow(row)
		iconDef := d
		for _, learned := range a.state.Skills {
			if learned.ID == key.ID {
				iconDef = a.skillDefs[sdata.SkillKey{ID: key.ID, Level: learned.Level}]
				break
			}
		}
		if file, uv, ok := ui.SkillIcon(iconDef.Icon); ok {
			if tex := a.assets.Texture("interface/" + file); tex != nil {
				tint := white
				if _, known := a.learnedSkill(key.ID); !known {
					tint = [4]float32{64.0 / 255, 64.0 / 255, 64.0 / 255, 1}
				}
				a.sprites.Draw(tex, float32(x+cx), float32(y+cy), 32, 32, uv.U0, uv.V0, uv.U1, uv.V1, tint)
				if until := a.skills.cooldowns[key.ID]; until > a.clock {
					ratio := float32(1)
					if total := a.skillCooldownTotal(key.ID, iconDef); total > 0 {
						ratio = float32(min(1, (until-a.clock)/total))
					}
					a.sprites.DrawCooldown(a.white, float32(x+cx), float32(y+cy), 32, ratio, [4]float32{1, 0, 0, 80.0 / 255})
					text := fmt.Sprintf("%.0f", math.Ceil(until-a.clock))
					a.font.Draw(a.sprites, text, x+cx+16-a.font.Width(text)/2, y+cy+9, [4]float32{1, 1, 0, 1}, 32)
				}
			}
		}
		name := iconDef.Name
		if q := a.skills.assign; q != nil && a.state.Skills[uint8(q.Number)].ID == key.ID {
			name = "> " + name
		}
		nameY, nameTint := y+cy+3, white
		a.font.DrawScaled(a.sprites, name, float32(x+88), float32(nameY), 1, nameTint, 184)
		learned, hasLearned := a.learnedSkill(key.ID)
		if !hasLearned || key.Level > learned.Level && d.RequiredLevel > 0 {
			levelColor, pointColor := white, white
			if own, ok := a.selfSlot(); ok && own.Level < d.RequiredLevel {
				levelColor = [4]float32{1, 100.0 / 255, 100.0 / 255, 1}
			}
			if a.state.Details.SkillPoint < uint16(d.Points) {
				pointColor = [4]float32{1, 100.0 / 255, 100.0 / 255, 1}
			}
			a.font.Draw(a.sprites, fmt.Sprintf("%s : %s %2d", a.msg.Get(5249), a.msg.Get(5065), d.RequiredLevel), x+88, y+cy+19, levelColor, 100)
			a.font.Draw(a.sprites, fmt.Sprintf("%s %2d", a.msg.Get(480), d.Points), x+190, y+cy+19, pointColor, 85)
		}
	}

	if row, ok := ui.SkillBookHit(a.lastMouseX-x, a.lastMouseY-y); ok && a.skills.offset+row < len(keys) {
		key := keys[a.skills.offset+row]
		if k, ok := a.learnedSkill(key.ID); ok {
			key.Level = k.Level
		}
		a.queueSkillTooltip(key)
	}

}

// Both keyboard and mouse resolve the same server-assigned slot.
func (a *App) actionPacket(index int) []byte {
	if index < 0 || index >= ui.TotalActionSlots || a.state.Self.Dead {
		return nil
	}
	for _, q := range a.state.QuickSlots {
		if int(q.Bar)*ui.ActionSlots+int(q.Slot) == index && q.Bag <= 5 && q.Number < 24 {
			if a.inventory.pending || a.shop.pending {
				return nil
			}
			it, ok := a.state.Inventory[[2]uint8{q.Bag, uint8(q.Number)}]
			if !ok {
				return nil
			}
			if q.Bag > 0 {
				if slots := inventoryEquipSlots(it.Type); len(slots) > 0 {
					destination := slots[0]
					for _, candidate := range slots {
						if a.state.Inventory[[2]uint8{0, candidate}].Type == 0 {
							destination = candidate
							break
						}
					}
					// Keep the shortcut on its carried position: the server swaps the
					// previously equipped item into that position for the next press.
					return proto.ItemMovePacket(q.Bag, uint8(q.Number), 0, destination)
				}
			}
			if it.Type == 42 && q.Bag == 0 && q.Number == 13 {
				return proto.UseVehiclePacket()
			}
			if a.itemCooldown(it) > 0 {
				return nil
			}
			return a.inventoryUsePacket(q.Bag, uint8(q.Number), it)
		}
	}
	if k := a.skillBar()[index]; k != nil {
		return a.learnedSkillPacket(*k)
	}
	return nil
}

func (a *App) learnedSkillPacket(k proto.LearnedSkill) []byte {
	if a.state.Self.Mounted || a.state.Evolution.Generation != 0 {
		return nil
	}
	def := a.skillDefs[sdata.SkillKey{ID: k.ID, Level: k.Level}]
	if def.Target == proto.SkillTargetRaid && !proto.SupportsRaidSkillTarget(def.Effect) {
		return nil
	}
	if potential.Is(def.Effect, def.Detail) {
		return nil // triggers by itself; a bar slot only shows it and its reuse
	}
	if a.skills.cooldowns[k.ID] > a.clock {
		a.systemMessage(1, 215, nil)
		return nil
	}
	if !a.skillResourcesAvailable(def) {
		return nil
	}
	if def.Effect == 5 {
		// A trap is left on the ground where the caster stands: no victim is needed.
		return proto.UseSkillPacket(k.Number, 0, false)
	}
	target := a.resolveSkillTarget(def)
	if def.Target == 6 && def.Effect != 2 && def.Effect != 4 {
		// A caster-centred area is valid with no selected victim; keep the mob
		// opcode so its recipients are resolved by the server's area route.
		return proto.UseSkillPacket(k.Number, 0, false)
	}
	if !a.validSkillTarget(def, target) {
		if a.friendlyMob(a.state.Entities[target]) {
			a.systemMessage(17, 317, nil)
		}
		return nil
	}
	userTarget := target == a.state.SelfID || a.state.Party.Member(target) != nil
	if e := a.state.Entities[target]; e != nil && e.Kind == game.KindUser {
		userTarget = true
	}
	return proto.UseSkillPacket(k.Number, target, userTarget)
}
func (a *App) learnedSkill(id uint16) (proto.LearnedSkill, bool) {
	if sdata.RetiredPlayerSkill(id) {
		return proto.LearnedSkill{}, false
	}
	for _, k := range a.state.Skills {
		if k.ID == id {
			return k, true
		}
	}
	return proto.LearnedSkill{}, false
}
func (a *App) drawSkillIcon(k proto.LearnedSkill, x, y int) {
	d := a.skillDefs[sdata.SkillKey{ID: k.ID, Level: k.Level}]
	if file, uv, ok := ui.SkillIcon(d.Icon); ok {
		if tex := a.assets.Texture("interface/" + file); tex != nil {
			a.sprites.Draw(tex, float32(x), float32(y), 32, 32, uv.U0, uv.V0, uv.U1, uv.V1, white)
		}
	}
	ui.DrawSkillLevel(a.sprites, a.font, x, y, k.Level)
}

func (a *App) useAction(index int) {
	if a.world == nil {
		return
	}
	if index >= 0 && index < ui.TotalActionSlots {
		a.skills.pressedUntil[index] = a.clock + .15
	}
	if action, ok := a.localAction(index); ok {
		a.activateSubAction(action)
		return
	}
	if !a.state.Self.Dead && !a.inventory.pending && !a.shop.pending {
		for _, q := range a.state.QuickSlots {
			if int(q.Bar)*ui.ActionSlots+int(q.Slot) == index && q.Bag > 0 && q.Bag <= 5 && q.Number < 24 && a.openAppearanceEditor([2]uint8{q.Bag, uint8(q.Number)}) {
				return
			}
		}
	}
	if p := a.actionPacket(index); p != nil {
		a.dispatchShortcut(p)
	}
}

func (a *App) drawActionBar(w, h int) {
	var slots [ui.TotalActionSlots]ui.ActionSlot
	for i, k := range a.skillBar() {
		if k == nil {
			continue
		}
		d := a.skillDefs[sdata.SkillKey{ID: k.ID, Level: k.Level}]
		slot := &slots[i]
		slot.Cooldown = max(0, a.skills.cooldowns[k.ID]-a.clock)
		slot.CooldownDuration = a.skillCooldownTotal(k.ID, d)
		slot.Level = k.Level
		slot.Label = fmt.Sprintf("%s Lv%d | MP %s SP %s", d.Name, k.Level, a.skillCostValue(d.MP), a.skillCostValue(d.SP))
		if file, uv, ok := ui.SkillIcon(d.Icon); ok {
			slot.Icon, slot.UV = a.assets.Texture("interface/"+file), uv
		}
	}
	for _, q := range a.state.QuickSlots {
		if q.Bar >= ui.ActionPages || q.Slot >= ui.ActionSlots || q.Bag > 5 || q.Number >= 24 {
			continue
		}
		it := a.state.Inventory[[2]uint8{q.Bag, uint8(q.Number)}]
		slot := &slots[int(q.Bar)*ui.ActionSlots+int(q.Slot)]
		slot.Label, slot.Count = a.tr(12263), a.itemCount(it.Type, it.TypeID, it.Count)
		if d := a.itemsItem(it.Type, it.TypeID); d != nil {
			slot.Label = fmt.Sprintf("%s x%d", d.Name, it.Count)
			slot.Badge = a.itemBadge(d, &it)
			slot.Cooldown = a.itemCooldown(it)
			slot.CooldownDuration = itemCooldownDuration(d)
			if file, uv, ok := ui.ItemIcon(it.Type, d.Icon); ok {
				slot.Icon, slot.UV = a.assets.Texture("interface/"+file), uv
			}
		}
	}
	for i := range slots {
		if action, ok := a.localAction(i); ok {
			u, v := float32(action%4)/4, float32(action/4)/4
			slots[i] = ui.ActionSlot{Icon: a.assets.Texture("interface/icon/icon_sub.png"), UV: ui.UV{U0: u, V0: v, U1: u + .25, V1: v + .25}, Label: a.subActionName(uint8(action))}
		}
	}
	for i := range slots {
		slots[i].Pressed = a.skills.pressedUntil[i] > a.clock
	}
	a.actionBar.Draw(a.sprites, a.font, a.white, w, h, slots, a.skills.heldActions, a.itemCountTip())
	a.queueActionTooltip(w, h)
}

// skillCostValue is how a skill cost reads: a cost of 1 spends the whole pool,
// which the client's own SysMsg 5322 says instead of the number.
func (a *App) skillCostValue(cost uint16) string {
	if cost == 1 {
		if all := strings.TrimSpace(a.msg.Get(5322)); all != "" {
			return all
		}
	}
	return fmt.Sprint(cost)
}

// Resource failures never start predicted animation, sound or an approach.
func (a *App) skillResourcesAvailable(d sdata.Skill) bool {
	for _, cost := range []struct {
		needed    uint16
		available uint32
		label     int
	}{{d.MP, a.state.Pools.MP, 418}, {d.SP, a.state.Pools.SP, 417}} {
		// Original cost 1 consumes the current pool, rather than one point.
		if cost.needed != 1 && uint32(cost.needed) > cost.available {
			a.systemMessage(1, 214, map[string]string{"hp": a.msg.Get(cost.label)})
			return false
		}
	}
	return a.skillWeaponAvailable(d)
}

// skillWeaponAvailable mirrors CUser::EnableUseSkillUser / client 0x5764d0:
// no weapon, or one the skill does not list, gives SysMsg 314 and the error
// sound. Skills listing no weapon at all (item buffs) are unrestricted.
func (a *App) skillWeaponAvailable(d sdata.Skill) bool {
	listed := d.NeedShield
	for _, ok := range d.NeedWeapon {
		listed = listed || ok
	}
	if !listed || a.state == nil {
		return true
	}
	w := a.state.Inventory[[2]uint8{0, 5}]
	rt := int(itemtype.Real(w.Type))
	allowed := w.Type != 0 && (d.NeedShield || rt >= 1 && rt <= len(d.NeedWeapon) && d.NeedWeapon[rt-1])
	if !allowed {
		a.systemMessage(17, 314, nil) // plays the error cue itself
	}
	return allowed
}
