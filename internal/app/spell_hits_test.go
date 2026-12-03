package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
)

func TestFlyingSpellCarriesDamageAndDeath(t *testing.T) {
	a := inputApp()
	a.state.SelfID = 1
	e := &game.Entity{ID: 2, Kind: game.KindMob, Dead: true}
	a.state.Entities = map[uint32]*game.Entity{2: e}
	applied := 0
	hit := &spellHit{source: 1, target: 2, entity: e, damage: 30, apply: func() { applied++ }}
	a.wv.projectiles = []skillProjectile{{target: 2, hit: hit}}
	if a.pendingDamage(2) != 30 || !a.noticeDeath(2) {
		t.Fatal("a spell in flight did not hold its damage and death")
	}
	a.wv.projectiles[0].hit = nil
	a.landSpellHit(hit)
	if applied != 1 || a.deathHeld(2) || a.pendingDamage(2) != 0 {
		t.Fatal("arrival did not apply the hit once", applied)
	}
	a.wv.spellHit = &spellHit{source: 1, target: 2, entity: e, apply: func() { applied++ }}
	a.releaseSpellHit()
	a.releaseSpellHit()
	if applied != 2 {
		t.Fatal("a spell without missile must apply at once", applied)
	}
}
