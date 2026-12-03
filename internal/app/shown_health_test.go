package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
)

func TestHealthBarWaitsForTheBlow(t *testing.T) {
	a := inputApp()
	a.state.SelfID = 1
	e := &game.Entity{ID: 2, Kind: game.KindMob}
	a.state.Entities = map[uint32]*game.Entity{2: e}
	var last shownHealth
	check := func(step string, hp, want uint32) {
		t.Helper()
		if got := a.visibleHealth(&last, 2, hp, 100); got != want {
			t.Fatalf("%s: %d, want %d", step, got, want)
		}
	}
	check("idle", 100, 100)
	a.wv.pendingNumbers = []pendingNumber{{target: 2, damage: 10}, {target: 2, damage: 10}}
	check("attack before its health packet", 100, 100)
	check("both halves in the air", 80, 100)
	a.wv.pendingNumbers = a.wv.pendingNumbers[:1]
	check("one half landed", 80, 90)
	a.wv.pendingNumbers = nil
	check("landed", 80, 80)
	a.wv.physicalProjectiles = []physicalProjectile{{result: proto.AttackResult{Target: 2, HP: 500}}}
	e.Dead = true
	a.noticeDeath(2)
	check("overkill in flight", 0, 80)
	a.landDeath(2, 0)
	check("felled", 0, 0)
}
