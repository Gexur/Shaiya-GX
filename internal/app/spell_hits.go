package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
)

// spellHit is the result carried by a flying spell. Game.exe 0x450650 stores
// the damage on the missile and 0x40e760 applies it on arrival (0x418030).
type spellHit struct {
	source, target uint32
	entity         *game.Entity
	damage         uint16
	apply          func()
}

// holdSpellHit keeps a flying spell's result until its missile is launched.
func (a *App) holdSpellHit(r proto.SkillResult, d sdata.Skill) bool {
	if r.Target == 0 || r.Target == r.Source {
		return false
	}
	if flight, _ := skillEffectLibraries(r, d); flight == "" {
		return false
	}
	show := a.showsNumber(r.Source, r.Target)
	a.wv.spellHit = &spellHit{source: r.Source, target: r.Target, entity: a.state.Entities[r.Target], damage: r.HP, apply: func() {
		a.playCharacterDamageVoice(r.Target, r.Result, r.HP)
		a.playEntitySound(r.Target, skillHitSound(r))
		if show && (r.HP > 0 || r.Result == 3) {
			a.showCombatNumber(r.Target, r.HP, r.Result == 1, r.Result == 3, combatDamage)
		}
	}}
	return true
}

// releaseSpellHit applies at once a result whose spell launched no missile.
func (a *App) releaseSpellHit() {
	if a.wv == nil || a.wv.spellHit == nil {
		return
	}
	hit := a.wv.spellHit
	a.wv.spellHit = nil
	a.landSpellHit(hit)
}

func (a *App) landSpellHit(hit *spellHit) {
	if hit == nil {
		return
	}
	if hit.target == a.state.SelfID || a.state.Entities[hit.target] == hit.entity {
		hit.apply()
	}
	a.landDeath(hit.target, hit.source)
}
