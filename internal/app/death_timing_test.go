package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
)

func TestDeathWaitsOnlyWhileABlowIsPending(t *testing.T) {
	a := inputApp()
	a.state.SelfID = 1
	a.state.Entities = map[uint32]*game.Entity{2: {ID: 2, Kind: game.KindUser, Dead: true}}
	if a.noticeDeath(2) {
		t.Fatal("death without a blow in the air was delayed")
	}
	a.wv.pendingNumbers = []pendingNumber{{target: 2}}
	if !a.noticeDeath(2) || !a.deathHeld(2) {
		t.Fatal("death did not wait for the pending blow")
	}
	a.updateDeathWaits()
	if !a.deathHeld(2) {
		t.Fatal("death released before contact")
	}
	a.landDeath(2, 0)
	if a.deathHeld(2) {
		t.Fatal("contact did not release the death")
	}
	a.noticeDeath(2)
	a.wv.pendingNumbers = nil
	a.updateDeathWaits()
	if a.deathHeld(2) {
		t.Fatal("a dropped blow left the victim standing")
	}
	a.wv.pendingNumbers = []pendingNumber{{target: 2}}
	a.noticeDeath(2)
	a.clock += deathWaitLimit
	a.updateDeathWaits()
	if a.deathHeld(2) {
		t.Fatal("a stalled blow left the victim standing")
	}
}

func TestDeadMobLeavesTheTargetFrameWhenItFalls(t *testing.T) {
	a := inputApp()
	a.state.SelfID = 1
	a.state.Entities = map[uint32]*game.Entity{2: {ID: 2, Kind: game.KindMob, Dead: true}, 3: {ID: 3, Kind: game.KindUser, Dead: true}}
	a.state.Target = 2
	a.wv.pendingNumbers = []pendingNumber{{target: 2}}
	a.noticeDeath(2)
	a.updateDeathWaits()
	if a.visiblyDead(a.state.Entities[2]) {
		t.Fatal("name dropped before the killing blow landed")
	}
	if a.state.Target != 2 {
		t.Fatal("target dropped before the killing blow landed")
	}
	a.wv.pendingNumbers = nil
	a.updateDeathWaits()
	if !a.visiblyDead(a.state.Entities[2]) {
		t.Fatal("name kept after the monster fell")
	}
	if a.state.Target != 0 {
		t.Fatal("target kept after the monster fell")
	}
	a.state.Target = 3
	a.updateDeathWaits()
	if a.state.Target != 3 {
		t.Fatal("a dead player must stay selected")
	}
}
