package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

type attackSound struct {
	actionClock
	source, entity uint32
	file           string
	pos            render.V3
}

// queueAttackSounds schedules the swing cue at the original animation threshold
// (0x41b300). A ranged shot owns its hit cue: it lands when the missile does.
func (a *App) queueAttackSounds(r proto.AttackResult, weapon uint8, actor *scene.Character, ranged bool) {
	if a.sound == nil || len(a.wv.attackSounds)+3 > 64 || (r.Result != 0 && r.Result != 1 && r.Result != 3) {
		return
	}
	swing, hit := scene.WeaponSounds(weapon, r.Result == 1, a.attackVariant)
	queue := func(file string, entity uint32, time float32) {
		pos, ok := a.effectPosition(entity)
		if file != "" && ok {
			a.wv.attackSounds = append(a.wv.attackSounds, attackSound{actionClock{actor, actor.ActionID(), time}, r.Source, entity, file, pos})
		}
	}
	queue(swing, r.Source, scene.WeaponSwingTime(weapon))
	// Two-hit actions (daggers, claws, dual swords) carry a second contact
	// marker: deliverAttackResult splits the damage there, so the impact sound
	// must follow every marker, not only the earliest one.
	if !ranged && r.Result <= 1 && r.HP > 0 {
		first, second := actor.ContactTimes()
		if first == 0 {
			first = actor.ContactTime()
		}
		if first > 0 {
			queue(hit, r.Target, first)
			if second > first && r.HP/2 > 0 {
				queue(hit, r.Target, second)
			}
		}
	}
}

func (a *App) updateAttackSounds() {
	if a.wv == nil {
		return
	}
	kept := a.wv.attackSounds[:0]
	for _, cue := range a.wv.attackSounds {
		due, alive := cue.ready(a.playerActor(cue.source))
		if !alive {
			continue
		}
		if !due {
			kept = append(kept, cue)
			continue
		}
		if pos, ok := a.effectPosition(cue.entity); ok {
			cue.pos = pos
		}
		a.playSound(cue.file, cue.pos[0], cue.pos[2])
	}
	clear(a.wv.attackSounds[len(kept):])
	a.wv.attackSounds = kept
}

// pendingNumber is a blow's effects waiting for its swing's contact marker.
type pendingNumber struct {
	actionClock
	target uint32
	damage uint16
	apply  func()
}

func (a *App) updatePendingNumbers() {
	if a.wv == nil {
		return
	}
	kept := a.wv.pendingNumbers[:0]
	for _, n := range a.wv.pendingNumbers {
		// A replaced or cancelled action must not swallow the result.
		due, alive := n.ready(n.actor)
		if !due && alive {
			kept = append(kept, n)
			continue
		}
		n.apply()
	}
	clear(a.wv.pendingNumbers[len(kept):])
	a.wv.pendingNumbers = kept
	a.updateDeathWaits()
}
