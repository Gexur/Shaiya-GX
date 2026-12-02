package world

import (
	"cmp"
	"slices"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

// Each complete native armor line uses the same TypeID for helmet, chest,
// pants, gloves and boots. Light and Fury have separate item type ranges.
var botArmorTiers = [...]uint8{36, 29, 22, 6, 5, 4, 3, 2, 1}

var botWeaponFamilies = [2][6][]uint8{
	{{2, 5, 6}, {1, 7}, {9, 15}, {13, 14}, {12}, {12, 10}},
	{{4, 5, 6}, {3, 7}, {9, 15}, {11, 13}, {12}, {12, 10}},
}

type botArmorSet [5]*db.ItemDef

type botOutfits struct {
	armor           []botArmorSet
	weapons, cloaks []*db.ItemDef
	shield          *db.ItemDef
}

type botEquipment struct {
	weapons         [16][]*db.ItemDef
	shields, cloaks []*db.ItemDef
	outfits         map[[3]uint8]botOutfits
}

func newBotEquipment(defs *db.Defs) *botEquipment {
	gear := &botEquipment{outfits: make(map[[3]uint8]botOutfits)}
	for _, item := range defs.Items {
		if item.TypeID == 0 {
			continue
		}
		switch family := realType(item.Type); {
		case isWeaponReal(family) && item.ReqLevel != 0 && !strings.HasPrefix(item.Name, "?"):
			gear.weapons[family] = append(gear.weapons[family], item)
		case family == 19 && item.ReqLevel != 0 && !strings.HasPrefix(item.Name, "?"):
			gear.shields = append(gear.shields, item)
		case family == 24:
			gear.cloaks = append(gear.cloaks, item)
		}
	}
	byLevel := func(a, b *db.ItemDef) int {
		return cmp.Or(cmp.Compare(b.ReqLevel, a.ReqLevel), cmp.Compare(a.Type, b.Type), cmp.Compare(a.TypeID, b.TypeID))
	}
	for _, items := range gear.weapons {
		slices.SortFunc(items, byLevel)
	}
	slices.SortFunc(gear.shields, byLevel)
	return gear
}

func (g *botEquipment) forCharacter(defs *db.Defs, ch *db.Character, faction uint8) botOutfits {
	key := [3]uint8{ch.Race, ch.Class, ch.Gender}
	if outfit, ok := g.outfits[key]; ok {
		return outfit
	}

	var outfit botOutfits
	for _, tier := range botArmorTiers {
		id := tier + 85*(ch.Class/2)
		helmetType := uint8(16 + 15*faction)
		var armor botArmorSet
		for slot, offset := range [...]uint8{0, 1, 2, 4, 5} {
			item := defs.Items[db.ItemKey{Type: helmetType + offset, TypeID: id}]
			if !canEquip(ch, item, uint8(slot), nil) || strings.HasPrefix(item.Name, "?") {
				break
			}
			armor[slot] = item
		}
		if armor[len(armor)-1] != nil {
			outfit.armor = append(outfit.armor, armor)
			if len(outfit.armor) == 3 {
				break
			}
		}
	}
	for _, family := range botWeaponFamilies[faction][ch.Class] {
		for _, item := range g.weapons[family] {
			if canEquip(ch, item, weaponSlot, nil) {
				outfit.weapons = append(outfit.weapons, item)
				break
			}
		}
	}
	for _, item := range g.shields {
		if canEquip(ch, item, 6, nil) {
			outfit.shield = item
			break
		}
	}
	for _, item := range g.cloaks {
		if canEquip(ch, item, 7, nil) {
			outfit.cloaks = append(outfit.cloaks, item)
		}
	}
	g.outfits[key] = outfit
	return outfit
}

func botItem(def *db.ItemDef, slot uint8) db.Item {
	return db.Item{Type: def.Type, TypeID: def.TypeID, Slot: slot, Count: 1}
}
