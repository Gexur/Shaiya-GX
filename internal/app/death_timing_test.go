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
