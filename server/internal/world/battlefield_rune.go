package world

import "time"

// Native SkillAbilityType::BattlefieldRune.
const abilityBattlefieldRune = 47

type battlefieldRune struct {
	bonus uint32
	ends  time.Time
}

func (p *ConnectedPlayer) setBattlefieldRunes(buffs []ActiveBuff) {
	p.mailMu.Lock()
	defer p.mailMu.Unlock()
	p.battlefieldRunes = p.battlefieldRunes[:0]
	for _, buff := range buffs {
		if buff.MapCurse || buff.Effect != typeEffectBuff {
			continue
		}
		for _, ability := range buff.Abilities {
			if ability.Type == abilityBattlefieldRune && ability.Value > 0 {
				p.battlefieldRunes = append(p.battlefieldRunes, battlefieldRune{uint32(ability.Value), buff.EndsAt})
			}
		}
	}
}

func battlefieldRuneBonus(runes []battlefieldRune, now time.Time) uint32 {
	var bonus uint32
	for _, rune := range runes {
		if now.Before(rune.ends) {
			bonus = max(bonus, rune.bonus)
		}
	}
	return bonus
}
