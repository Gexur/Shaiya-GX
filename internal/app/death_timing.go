package app

import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
)

// The native death handlers (0x564e50, 0x564d40) only mark a victim whose
// lethal blow is still in the air. The weapon or missile contact that lands it
// starts the death (0x4332c0, 0x419dd0).

// deathWaitLimit is a GX safeguard for a blow whose attacker stops updating.
const deathWaitLimit = 4.0

func (a *App) blowPending(victim uint32) bool {
	v := a.wv
	for _, n := range v.pendingNumbers {
		if n.target == victim {
			return true
		}
	}
	for _, p := range v.projectiles {
		if p.hit != nil && p.hit.target == victim {
			return true
		}
	}
	for _, p := range v.physicalProjectiles {
		if p.result.Target == victim {
			return true
		}
	}
	for _, m := range v.mobs {
		if m.attackImpact != nil && m.attackImpact.result.Target == victim {
			return true
		}
	}
	return false
}

// deathHeld reports that a confirmed death still waits for its contact.
func (a *App) deathHeld(victim uint32) bool {
	if a.wv == nil {
		return false
	}
	_, held := a.wv.deathWaits[victim]
	return held
}

// visiblyDead reports a death that has started on screen. A victim whose
// lethal blow is still in the air keeps its name, plate and target effects.
func (a *App) visiblyDead(e *game.Entity) bool { return e.Dead && !a.deathHeld(e.ID) }

// noticeDeath handles a death packet and reports whether it waits for a blow.
func (a *App) noticeDeath(victim uint32) bool {
	if !a.blowPending(victim) {
		return false
	}
	if a.wv.deathWaits == nil {
		a.wv.deathWaits = map[uint32]float64{}
	}
	a.wv.deathWaits[victim] = a.clock + deathWaitLimit
	return true
}

// landDeath starts a waiting death. A monster felled by a melee contact turns
// to its killer (0x418030); missiles and monster blows leave it as it stood.
func (a *App) landDeath(victim, meleeAttacker uint32) {
	if !a.deathHeld(victim) {
		return
	}
	delete(a.wv.deathWaits, victim)
	e := a.state.Entities[victim]
	if m := a.wv.mobs[victim]; m != nil && e != nil && m.entity == e {
		a.presentMobDeath(m)
		if from, ok := a.effectPosition(meleeAttacker); ok && meleeAttacker != 0 {
			if dir := from.Sub(m.pos); dir[0]*dir[0]+dir[2]*dir[2] > .000001 {
				m.yaw = math.Atan2(float64(dir[0]), float64(dir[2]))
				m.heading = m.yaw
				m.placeActor()
			}
		}
		return
	}
	a.startPlayerDeath(victim)
}

func (a *App) startPlayerDeath(id uint32) {
	if c := a.playerActor(id); c != nil {
		c.PlayAction(9, true)
	}
	a.playCharacterVoice(id, voiceDeath)
}

// updateDeathWaits releases deaths whose blow was dropped without a contact.
func (a *App) updateDeathWaits() {
	if a.wv == nil || a.state == nil {
		return
	}
	for id, deadline := range a.wv.deathWaits {
		alive := id == a.state.SelfID && !a.state.Self.Dead
		if e := a.state.Entities[id]; e != nil && id != a.state.SelfID {
			alive = !e.Dead
		}
		switch {
		case alive:
			delete(a.wv.deathWaits, id) // revived or respawned while waiting
		case a.clock >= deadline || !a.blowPending(id):
			a.landDeath(id, 0)
		}
	}
	a.releaseDeadTarget()
}

// releaseDeadTarget drops a monster from the target frame when its death
// starts, not when the packet arrives (0x50b6a0 and 0x44c2c0 test the dying
// state 4 set by 0x4332c0). A dead player stays selected, as in the original.
func (a *App) releaseDeadTarget() {
	e := a.state.Entities[a.state.Target]
	if e != nil && e.Kind == game.KindMob && e.Dead && !a.deathHeld(e.ID) && !a.blowPending(e.ID) {
		a.state.Target = 0
	}
}

// noticeMobDeath anchors the monster at the server's drop point. With a blow
// in the air it stands there until the contact.
func (a *App) noticeMobDeath(m *mobActor) {
	if !m.deathNotified {
		m.deathNotified, m.deathSound = true, true
	}
	if m.dead || !a.noticeDeath(m.entity.ID) {
		a.presentMobDeath(m)
		return
	}
	if !m.deathFrozen {
		m.freezeCorpse(m.entity, a.clock)
		m.placeActor()
	}
}

func (a *App) noticeCharacterDeath(p []byte) {
	if id := proto.NewReader(p).U32(); !a.noticeDeath(id) {
		a.startPlayerDeath(id)
	}
}
