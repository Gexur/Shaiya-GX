package app

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/attackspeed"
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/data/text"
	"github.com/Spelunkern/Shaiya-GX/internal/itemtype"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

type craftValues struct {
	stats   [9]uint16
	enchant uint8
}

// Craftname is ten decimal pairs: six attributes, HP/MP/SP in hundreds,
// then enchantment. Armor enchantment is encoded as 50 plus the level.
func parseCraftValues(name string) (craftValues, bool) {
	var out craftValues
	name = strings.TrimRight(name, " ")
	if len(name) != 20 {
		return out, false
	}
	var values [10]uint16
	for n := range values {
		a, b := name[n*2], name[n*2+1]
		if a < '0' || a > '9' || b < '0' || b > '9' {
			return craftValues{}, false
		}
		values[n] = uint16(a-'0')*10 + uint16(b-'0')
	}
	copy(out.stats[:], values[:9])
	for n := 6; n < 9; n++ {
		out.stats[n] *= 100
	}
	switch level := values[9]; {
	case level <= 49:
		out.enchant = uint8(level)
	case level > 50 && level <= 99:
		out.enchant = uint8(level - 50)
	}
	return out, true
}

func (a *App) craftSummary(name string) string {
	if strings.TrimSpace(name) == "" {
		return a.tr(12251)
	}
	v, ok := parseCraftValues(name)
	if !ok {
		return a.tr(12252)
	}
	names := [9]string{"STR", "DEX", "REC", "INT", "WIS", "LUC", "HP", "MP", "SP"}
	var parts []string
	for i, n := range v.stats {
		if n > 0 {
			parts = append(parts, fmt.Sprintf("%s +%d", names[i], n))
		}
	}
	if len(parts) == 0 {
		return a.tr(12251)
	}
	return strings.Join(parts, ", ")
}

type itemDetailLine struct {
	text  string
	color [4]float32
}

// itemNameColors is the native name palette selected by the item's ReqDex.
var itemNameColors = [...]uint32{0xffffff, 0x80ffff, 0x0080ff, 0x00ff40, 0xffff00, 0xff8000, 0xc8c8ff, 0xff00ff, 0x8000ff, 0xff80ff}

func itemNameColor(def *sdata.Item) [4]float32 {
	if n := int(def.RequiredStats[1]); n < len(itemNameColors) {
		return ui.RGBColor(itemNameColors[n])
	}
	return white
}

// Plain-text consumers of Item.SData omit its inline colour controls.
func stripItemColors(text string) string {
	var out strings.Builder
	for i := 0; i < len(text); {
		if strings.HasPrefix(text[i:], "{/c}") {
			i += 4
			continue
		}
		if strings.HasPrefix(text[i:], "{c") {
			end := i + 2
			for end < len(text) && text[end] >= '0' && text[end] <= '9' {
				end++
			}
			if end > i+2 && end < len(text) && text[end] == '}' {
				i = end + 1
				continue
			}
		}
		out.WriteByte(text[i])
		i++
	}
	return out.String()
}

func itemCountryAllows(country, race uint8) bool {
	switch country {
	case 0:
		return race == 0
	case 1:
		return race == 1
	case 2:
		return race == 0 || race == 1
	case 3:
		return race == 3
	case 4:
		return race == 2
	case 5:
		return race == 2 || race == 3
	default:
		return true
	}
}

// itemClassWarning is the red restriction row of native 0x4a3950: one short
// SysMsg naming the first requirement the character fails.
func (a *App) itemClassWarning(def *sdata.Item) (itemDetailLine, bool) {
	if a.state == nil || len(inventoryEquipSlots(def.Type)) == 0 {
		return itemDetailLine{}, false
	}
	own, ok := a.selfSlot()
	if !ok || int(own.Class) >= len(def.Classes) {
		return itemDetailLine{}, false
	}
	id := 0
	switch {
	case !itemCountryAllows(def.Country, own.Race) || def.Classes[own.Class] == 0:
		id = 5383 // "Class" also covers the faction and race
	case own.Level < def.MinLevel:
		id = 5385
	case def.Special == 64 && own.Gender == 1 || def.Special == 65 && own.Gender == 0:
		id = 5422
	default:
		return itemDetailLine{}, false
	}
	return itemDetailLine{a.tr(id), [4]float32{1, 0, 0, 1}}, true
}

type lapisTooltipBonuses struct {
	attackChanged bool
	absorption    uint32  // linked lapis
	money         *uint32 // set when the buyer's gold is known
	def, resist   uint32
	enchantRules  *proto.EnchantRules
}

// formatDefenseBonusLine follows native 0x4a3950: the row exists only when the
// item's own value is non-zero, and the active lapis total is appended as
// " +%3d".
func formatDefenseBonusLine(label string, base uint16, bonus uint32) string {
	switch {
	case base > 0 && bonus > 0:
		return fmt.Sprintf("%s %d +%3d", label, base, bonus)
	case base > 0:
		return fmt.Sprintf("%s %d", label, base)
	default:
		return ""
	}
}

// Native 0x4a3950 distinguishes equipment bonuses from consumable restoration.
// SysMsg owns labels; inline description controls remain archive data.
func itemDetailLines(def *sdata.Item, instance *proto.InventoryItem, count uint16, price string, gemName func(uint8) string, messages ...text.SysMsg) []itemDetailLine {
	return itemDetailLinesWithBonuses(def, instance, count, price, gemName, lapisTooltipBonuses{}, messages...)
}

func itemDetailLinesWithBonuses(def *sdata.Item, instance *proto.InventoryItem, count uint16, price string, gemName func(uint8) string, bonuses lapisTooltipBonuses, messages ...text.SysMsg) []itemDetailLine {
	instance = withoutCloakGems(instance)
	label := func(id int) string {
		if len(messages) > 0 {
			return messages[0].Lookup(id)
		}
		return text.Defaults[id]
	}
	lines := make([]itemDetailLine, 0, 20)
	add := func(text string, color [4]float32) {
		if text != "" {
			lines = append(lines, itemDetailLine{text, color})
		}
	}
	craft := craftValues{}
	if instance != nil {
		craft, _ = parseCraftValues(instance.Craft)
	}
	name := def.Name
	if craft.enchant > 0 {
		name = fmt.Sprintf("%s [%d]", name, craft.enchant)
	}
	add(name, itemNameColor(def))
	rt := itemtype.Real(def.Type)
	equipment := (rt >= 1 && rt <= 25) && !itemHasRestoration(def.Type)
	yellow := [4]float32{1, 1, 0, 1}
	if def.Type == 30 || def.Type == 95 {
		add(label(5181), white)
		// Use the same native target flags as placement. These fields are
		// overloaded on lapis/lapisias, rather than character requirements.
		for _, target := range []struct {
			typ uint8
			msg int
		}{
			{1, 5182}, {16, 5183},
			{17, 5184}, {18, 5185},
			{21, 5186}, {19, 5187},
			{20, 5188}, {22, 5189},
			{23, 5190},
			{40, 5381},
		} {
			if lapFitsItem(def, target.typ) {
				add(label(target.msg), white)
			}
		}
	}
	enchantAttack := itemWeaponEnchantAttack(def, instance, bonuses.enchantRules)
	if def.Attack != 0 || def.AttackAdd != 0 || enchantAttack != 0 {
		minAttack := uint32(def.Attack) + enchantAttack
		maxAttack := minAttack + uint32(def.AttackAdd)
		// Native 0x4a3950: linked lapis on the minimum attack tint the whole
		// row; an enchant alone keeps the label white and the value yellow.
		value := fmt.Sprintf("%4d -%4d", minAttack, maxAttack)
		switch {
		case bonuses.attackChanged:
			add(fmt.Sprintf("%s %s", label(5191), value), yellow)
		case enchantAttack != 0:
			add(fmt.Sprintf("%s {c3}%s{/c}", label(5191), value), white)
		default:
			add(fmt.Sprintf("%s %s", label(5191), value), white)
		}
	}
	if rt >= 1 && rt <= 15 {
		add(label(5192+int(attackspeed.Tier(def.AttackTime, 0))), white)
	} else if (equipment || def.Type == 30) && def.AttackTime > 0 {
		// GX row: SysMsg supplies the localized attack-speed prefix.
		prefix := strings.TrimSpace(strings.Replace(label(5197), label(5276), "", 1))
		add(fmt.Sprintf("%s +%d", prefix, def.AttackTime), [4]float32{1, 1, 0, 1})
	}
	// Native category 5 (weapons) never draws Defense/Resistance rows.
	if rt := itemtype.Real(def.Type); rt < 1 || rt > 15 {
		add(formatDefenseBonusLine(label(5202), def.Def, bonuses.def), white)
		add(formatDefenseBonusLine(label(5203), def.Resist, bonuses.resist), white)
	}
	if def.Attribute >= 1 && def.Attribute <= 8 && proto.FirecrackerVariant(def.Type, def.TypeID) == 0 {
		add(elementName(def.Attribute, messages...), [4]float32{1, 1, 0, 1})
	}
	hp, mp, sp := def.RecoveryHP, def.RecoveryMP, def.RecoverySP
	if itemHasRestoration(def.Type) {
		hp, mp, sp = 0, 0, 0
	}
	specs := []struct {
		name   string
		base   uint16
		remake uint16
	}{{label(5208) + "HP", hp, craft.stats[6]}, {label(5208) + "SP", sp, craft.stats[8]}, {label(5208) + "MP", mp, craft.stats[7]}}
	for i := range 6 {
		name := label(474 + i)
		specs = append(specs, struct {
			name   string
			base   uint16
			remake uint16
		}{name, def.Stats[i], craft.stats[i]})
	}
	orange := [4]float32{1, 135.0 / 255, 0, 1}
	bonus := func(i int, value uint16) string {
		if i < 3 {
			return fmt.Sprintf("%s +%d", specs[i].name, value)
		}
		return fmt.Sprintf("%s +%3d", specs[i].name, value)
	}
	for i, stat := range specs {
		if stat.base > 0 {
			text := bonus(i, stat.base)
			if stat.remake > 0 {
				text += fmt.Sprintf("  {r}(+%d){/r}", stat.remake)
			}
			add(text, yellow)
		}
	}
	for i, stat := range specs {
		if stat.base == 0 && stat.remake > 0 {
			add(bonus(i, stat.remake), orange)
		}
	}
	if (equipment || def.Type == 30) && def.Speed > 0 {
		add(label(5209), yellow)
	}
	if equipment || def.Type == 30 {
		if absorption := itemAbsorption(def, instance, bonuses.enchantRules) + bonuses.absorption; absorption > 0 {
			add(fmt.Sprintf("%s %s %d", label(5082), label(485), absorption), yellow)
		}
	}
	if def.Type != 30 && def.Type != 95 && def.MinLevel > 0 {
		add(fmt.Sprintf("%s %5d", label(5211), def.MinLevel), white)
	}

	if rest, ok := strings.CutPrefix(price, "Market:"); ok {
		// 0x4a3950 modes 3 (seller) and 4 (buyer): the standard price in grey,
		// then the selling or purchasing price of the stack in the gold tier
		// colour (0x4cb530), red when the buyer cannot afford it.
		parts := strings.Split(rest, "|")
		if len(parts) == 4 {
			base, _ := strconv.ParseUint(parts[1], 10, 32)
			total, _ := strconv.ParseUint(parts[2], 10, 32)
			id, _ := strconv.Atoi(parts[0])
			add(label(5218)+" : "+ui.GoldText(uint32(base)), [4]float32{128.0 / 255, 128.0 / 255, 128.0 / 255, 1})
			color := auctionRGB(ui.GoldRGB(uint32(total)))
			if parts[3] == "short" {
				color = [4]float32{1, 0, 0, 1}
			}
			add(label(id)+" : "+ui.GoldText(uint32(total)), color)
		}
	} else if rest, ok := strings.CutPrefix(price, "HouseBuy:"); ok {
		// 0x4a3950: inside a guild house a merchant tooltip shows the reduced
		// price under SysMsg 8025 (red when unaffordable), then the normal price in grey.
		parts := strings.Split(rest, "|")
		if len(parts) == 3 {
			color := white
			if parts[0] == "short" {
				color = [4]float32{1, 0, 0, 1}
			}
			add(label(8025)+" : "+parts[1], color)
			add(label(5220)+" : "+parts[2], [4]float32{150.0 / 255, 150.0 / 255, 150.0 / 255, 1})
		}
	} else if price != "" && price != "Sell: 0 gold" {
		id, amount := 5220, strings.TrimPrefix(price, "Buy:")
		if rest, ok := strings.CutPrefix(price, "Sell:"); ok {
			id, amount = 5219, rest
		}
		owned := false
		if rest, ok := strings.CutPrefix(price, "Own:"); ok {
			amount, owned = rest, true
		}
		amount = strings.TrimSpace(strings.TrimSuffix(amount, " gold"))
		if value, err := strconv.ParseUint(amount, 10, 32); err == nil {
			// Feature 0x24: gold tier colour; merchant stock is red when the
			// buyer falls short, an owned item never is.
			color := auctionRGB(ui.GoldRGB(uint32(value)))
			if id == 5220 && !owned && bonuses.money != nil && *bonuses.money < uint32(value) {
				color = [4]float32{1, 0, 0, 1}
			}
			add(label(id)+" : "+ui.GoldText(uint32(value)), color)
		} else {
			add(price, white)
		}
	}
	// Keep names available to nonvisual consumers; the tooltip places sockets
	// after its description, using the confirmed gem instance IDs.
	if instance != nil {
		for _, id := range instance.Gems {
			if id == 0 {
				continue
			}
			name := ""
			if gemName != nil {
				name = gemName(id)
			}
			if name == "" {
				name = strings.ReplaceAll(label(12303), "<v>", fmt.Sprint(id))
			}
			add("Lapis: "+name, white)
		}
	}
	for _, line := range strings.Split(strings.ReplaceAll(def.Description, `\n`, "\n"), "\n") {
		if text := strings.TrimSpace(line); text != "" {
			add(text, white)
		}
	}
	return lines
}

// These native item families use ConstHP/SP/MP as restoration amounts, not
// equipment max-pool bonuses (0x4a3950). Their descriptions carry that effect.
func itemHasRestoration(typ uint8) bool {
	switch typ {
	case 25, 44, 38, 41, 78, 79, 80, 100, 101, 102, 103:
		return true
	}
	return false
}

var defaultWeaponEnchantAttack = [21]uint32{0, 7, 14, 21, 31, 41, 51, 64, 77, 90, 106, 122, 138, 157, 176, 195, 217, 239, 261, 286, 311}

func itemEnchantEligibility(def *sdata.Item, instance *proto.InventoryItem) (craftValues, byte, bool) {
	rt := itemtype.Real(def.Type)
	if rt < 1 || rt > 25 || itemHasRestoration(def.Type) || instance == nil || def.Server == 0 || def.RequiredStats[4] == 0 || def.RequiredStats[4] >= 100 {
		return craftValues{}, 0, false
	}
	craft, ok := parseCraftValues(instance.Craft)
	if !ok || craft.enchant == 0 {
		return craftValues{}, 0, false
	}
	raw := strings.TrimRight(instance.Craft, " ")
	return craft, raw[18], true
}

func itemWeaponEnchantAttack(def *sdata.Item, instance *proto.InventoryItem, rules ...*proto.EnchantRules) uint32 {
	if rt := itemtype.Real(def.Type); rt < 1 || rt > 15 {
		return 0
	}
	craft, highDigit, ok := itemEnchantEligibility(def, instance)
	if !ok || highDigit >= '5' {
		return 0
	}
	if len(rules) > 0 && rules[0] != nil {
		return rules[0].WeaponBonus[craft.enchant]
	}
	if int(craft.enchant) < len(defaultWeaponEnchantAttack) {
		return defaultWeaponEnchantAttack[craft.enchant]
	}
	return 0
}

// itemAbsorption combines native Exp and eligible armor enchantment. Linked
// lapis are added by drawItemDetails; the craft level remains in the item name.
func itemAbsorption(def *sdata.Item, instance *proto.InventoryItem, rules ...*proto.EnchantRules) uint32 {
	return uint32(def.ExpAbsorb) + itemArmorEnchantAbsorption(def, instance, rules...)
}

// itemArmorEnchantAbsorption is the absorption added by armor enchantment.
func itemArmorEnchantAbsorption(def *sdata.Item, instance *proto.InventoryItem, rules ...*proto.EnchantRules) uint32 {
	craft, highDigit, ok := itemEnchantEligibility(def, instance)
	if !ok || highDigit < '5' {
		return 0
	}
	if len(rules) > 0 && rules[0] != nil {
		return rules[0].ArmorBonus[craft.enchant]
	}
	if craft.enchant <= 20 {
		return uint32(craft.enchant) * 5
	}
	return 0
}
