package world

import (
	"fmt"
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/pvprank"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

// Original EP4.5 game rules, recovered from ps_game.exe (with its PDB) by
// the Eternity reconstruction; each function names the original routine.
// Packet widths follow the 5.4 client, whose readers were checked in the
// client source.

func startingStats(family, job uint8) (str, dex, rec, intel, wis, luc uint16) {
	b := db.MustDefs().Classes[db.ClassKey{Race: family, Job: job}].Base
	return b.Str, b.Dex, b.Rec, b.Int, b.Wis, b.Luc
}

// familyPoolBonus is the per-family flat HP/MP/SP of CUser::InitEquipment.
func familyPoolBonus(family uint8) (hp, mp, sp uint32) {
	switch family {
	case 0:
		sp = 10
	case 1:
		mp = 10
	case 2:
		sp, mp = 5, 5
	case 3:
		hp = 10
	}
	return
}

// statusRow is StatusDefs for a job and level (falling back
// to the last defined level).
func statusRow(level uint16, job uint8) db.Status {
	status := db.MustDefs().Status
	for l := level; ; l-- {
		if st, ok := status[db.StatusKey{Level: l, Job: job}]; ok {
			return st
		}
		if l == 0 {
			return db.Status{HP: basePoolPerLevel, SP: basePoolPerLevel, MP: basePoolPerLevel}
		}
	}
}

// basePools are a character's base max HP/MP/SP per CUser::InitEquipment
// (0x00454560): StatusDefs scaled by 1.5, the family bonus and 5 per
// point of REC (HP), DEX (SP) and WIS (MP). Equipment adds on top.
func basePools(ch *db.Character) (hp, mp, sp uint32) {
	st := statusRow(ch.Level, ch.Class)
	const scale = 1.5
	hp = uint32(math.Trunc(float64(st.HP) * scale))
	mp = uint32(math.Trunc(float64(st.MP) * scale))
	sp = uint32(math.Trunc(float64(st.SP) * scale))
	fh, fm, fs := familyPoolBonus(ch.Race)
	hp += fh + uint32(ch.Rec)*5
	mp += fm + uint32(ch.Wis)*5
	sp += fs + uint32(ch.Dex)*5
	return
}

// newCharacterPools are the HP/MP/SP CUser::ProcessCharacterCreate stores:
// level-1 StatusDefs times 1.5, plus the
// family bonus and the stat-derived part.
func newCharacterPools(family, job uint8, rec, dex, wis uint16) (hp, mp, sp uint16) {
	st := statusRow(1, job)
	const m float32 = 1.5
	h, s, p := uint32(float32(st.HP)*m), uint32(float32(st.SP)*m), uint32(float32(st.MP)*m)
	fh, fm, fs := familyPoolBonus(family)
	return uint16(min(math.MaxInt16, h+fh+uint32(rec)*5)),
		uint16(min(math.MaxInt16, p+fm+uint32(wis)*5)),
		uint16(min(math.MaxInt16, s+fs+uint32(dex)*5))
}

// starterItems places BaseItemsDefs as CGameData::LoadBaseItem (0x004bf800)
// does: the configured Slot and Quality are ignored, the first item of
// type 1..19 is equipped as the weapon (slot 5) and the rest fill bag 1.
func starterItems(family, job uint8) []db.Item {
	defs := db.MustDefs()
	var out []db.Item
	weapon, next := false, uint8(0)
	for _, b := range defs.BaseItems[db.BaseItemKey{Family: family, Job: job}] {
		def := defs.Item(b.Type, b.TypeID)
		if b.Type == 0 || def == nil {
			continue
		}
		it := db.Item{Type: b.Type, TypeID: b.TypeID, Quality: def.Quality, Count: max(b.Count, 1)}
		if !weapon && b.Type <= 19 {
			it.Bag, it.Slot, weapon = 0, weaponSlot, true
		} else {
			it.Bag, it.Slot = 1, next
			next++
		}
		out = append(out, it)
	}
	return out
}

func addLevelPoints(current, perLevel uint16, levels uint32) uint16 {
	return uint16(min(math.MaxInt16, uint32(current)+uint32(perLevel)*levels))
}

func addLevelAttributes(ch *db.Character, gain db.Attributes, levels uint32) {
	ch.Str = addLevelPoints(ch.Str, gain.Str, levels)
	ch.Dex = addLevelPoints(ch.Dex, gain.Dex, levels)
	ch.Rec = addLevelPoints(ch.Rec, gain.Rec, levels)
	ch.Int = addLevelPoints(ch.Int, gain.Int, levels)
	ch.Wis = addLevelPoints(ch.Wis, gain.Wis, levels)
	ch.Luc = addLevelPoints(ch.Luc, gain.Luc, levels)
}

func levelUp(ch *db.Character, class db.ClassProgression) {
	ch.Level++
	addLevelAttributes(ch, class.PerLevel, 1)
	ch.StatPoint = addLevelPoints(ch.StatPoint, class.StatPointsPerLevel, 1)
	ch.SkillPoint = addLevelPoints(ch.SkillPoint, class.SkillPointsPerLevel, 1)
}

// mobExperience is CMob::GetExp (0x00491690) without the event
// multiplier: base * (1 + 0.2 * (mobLevel - userLevel + 1)), nothing when
// the mob is more than 9 levels above, never negative.
func mobExperience(mobLevel, base, userLevel uint16) uint32 {
	diff := int32(mobLevel) - int32(userLevel)
	if diff > 9 {
		return 0
	}
	factor := float64(diff+1)*0.2 + 1.0
	v := math.Trunc(float64(base) * factor)
	if v <= 0 || math.IsNaN(v) {
		return 0
	}
	return uint32(min(v, math.MaxInt32))
}

// sittingRecovery is CUser::UpdateRecover's sitting amount: 5% of the
// maximum, plus the sitting-recovery abilities' percent (10-12), plus the
// flat sitting recovery, truncated (the FISTP runs in chop mode).
func sittingRecovery(maxValue uint32, extraPct int32, flat uint32) uint32 {
	m := float64(float32(maxValue))
	v := math.Trunc(float64(float32(extraPct))*m*float64(float32(0.01)) + m*float64(float32(0.05)) + float64(float32(flat)))
	return uint32(max(v, 0))
}

// resetStats rebuilds attributes and the spendable budget from progression
// and the recorded PvP claims.
func resetStats(ch *db.Character) bool {
	class, ok := db.MustDefs().Classes[db.ClassKey{Race: ch.Race, Job: ch.Class}]
	if !ok {
		return false
	}
	b := class.Base
	ch.Str, ch.Dex, ch.Rec, ch.Int, ch.Wis, ch.Luc = b.Str, b.Dex, b.Rec, b.Int, b.Wis, b.Luc
	levels := uint32(max(ch.Level, 1) - 1)
	addLevelAttributes(ch, class.PerLevel, levels)
	var pvpPoints uint16
	for stage := uint8(1); stage <= min(ch.KillLevel, pvprank.RewardCount); stage++ {
		_, points, _, _ := pvprank.Reward(stage)
		pvpPoints += points
	}
	ch.StatPoint = addLevelPoints(pvpPoints, class.StatPointsPerLevel, levels)
	return true
}

// equipSlotRealType is the real item type each equipment slot takes in
// CUser::EnableEquipment (0x0045b450); 0 means any weapon, -1 no check.
var equipSlotRealType = map[uint8]int{0: 16, 1: 17, 2: 18, 3: 20, 4: 21, 5: 0, 6: 19, 7: 24, 8: 23,
	9: 22, 10: 22, 11: 25, 12: 25}

func isWeaponReal(rt uint8) bool  { return rt > 0 && rt < 16 }
func isOneHandReal(rt uint8) bool { return rt == 1 || rt == 3 || rt == 7 || rt == 9 }

// canEquip is CUser::EnableEquipment: level, slot type, two-handed
// weapons against shields, race (Items.Country), class
// and the sex-only items (Special 64/65).
func canEquip(ch *db.Character, def *db.ItemDef, slot uint8, items []db.Item) bool {
	return equipFailure(ch, def, slot, items) == ""
}

func equipFailure(ch *db.Character, def *db.ItemDef, slot uint8, items []db.Item) string {
	if def == nil {
		return "Item definition is unavailable."
	}
	if ch.Level < def.ReqLevel {
		return fmt.Sprintf("Requires level %d.", def.ReqLevel)
	}
	rt := realType(def.Type)
	equippedReal := func(s uint8) (uint8, bool) {
		if it := equippedItem(items, s); it != nil {
			return realType(it.Type), true
		}
		return 0, false
	}
	switch want, ok := equipSlotRealType[slot]; {
	case slot >= 14:
		return "This item cannot be equipped in that slot."
	case slot == 5:
		if !isWeaponReal(rt) {
			return "This item cannot be equipped in that slot or with the other equipped items."
		}
		if _, shield := equippedReal(6); shield && !isOneHandReal(rt) {
			return "This item cannot be equipped in that slot or with the other equipped items."
		}
	case slot == 6:
		if int(rt) != want {
			return "This item cannot be equipped in that slot or with the other equipped items."
		}
		if w, weapon := equippedReal(5); weapon && !isOneHandReal(w) {
			return "This item cannot be equipped in that slot or with the other equipped items."
		}
	case slot == 13:
		if def.Type != mountItemType {
			return "This item cannot be equipped in that slot or with the other equipped items."
		}
	case ok && int(rt) != want:
		return "This item cannot be equipped in that slot or with the other equipped items."
	}
	race := ch.Race
	switch def.Country {
	case 0, 1:
		if race != def.Country {
			return "This item is not available for your race."
		}
	case 2:
		if race != 0 && race != 1 {
			return "This item is not available for your race."
		}
	case 3:
		if race != 3 {
			return "This item is not available for your race."
		}
	case 4:
		if race != 2 {
			return "This item is not available for your race."
		}
	case 5:
		if race != 2 && race != 3 {
			return "This item is not available for your race."
		}
	}
	if int(ch.Class) >= len(def.Classes) || !def.Classes[ch.Class] {
		return "This item is not available for your class."
	}
	switch def.Special {
	case 64:
		if ch.Gender == 1 {
			return "This item is restricted to male characters."
		}
	case 65:
		if ch.Gender == 0 {
			return "This item is restricted to female characters."
		}
	}
	return ""
}
