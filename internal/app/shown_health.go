package app

// The original subtracts each blow's damage at its contact (0x418030, 0x4338f0,
// 0x431da0), while the server's health arrives with the attack. Health bars add
// back the blows still in the air.

type shownHealth struct {
	id, hp uint32
}

// pendingDamage is the confirmed damage that has not visibly landed yet.
func (a *App) pendingDamage(id uint32) uint32 {
	if a.wv == nil {
		return 0
	}
	sum := uint32(0)
	for _, n := range a.wv.pendingNumbers {
		if n.target == id {
			sum += uint32(n.damage)
		}
	}
	for _, p := range a.wv.projectiles {
		if p.hit != nil && p.hit.target == id {
			sum += uint32(p.hit.damage)
		}
	}
	for _, p := range a.wv.physicalProjectiles {
		if p.result.Target == id {
			sum += uint32(p.result.HP)
		}
	}
	for _, m := range a.wv.mobs {
		if m.attackImpact != nil && m.attackImpact.result.Target == id {
			sum += uint32(m.attackImpact.result.HP)
		}
	}
	return sum
}

// visibleHealth is the health to draw for id. A pending blow never raises it
// above what was last drawn, which also covers overkill damage.
func (a *App) visibleHealth(last *shownHealth, id, hp, limit uint32) uint32 {
	dead := false
	if a.state != nil {
		e := a.state.Entities[id]
		dead = e != nil && e.Dead || id == a.state.SelfID && a.state.Self.Dead
	}
	pending := a.pendingDamage(id)
	if dead && pending > 0 && !a.deathHeld(id) {
		pending = 0 // the first contact of a lethal blow already felled it
	}
	if pending > 0 {
		total := hp + pending
		if last.id == id && last.hp >= hp {
			total = min(total, last.hp)
		} else if limit > 0 {
			total = min(total, max(hp, limit))
		}
		hp = total
	}
	*last = shownHealth{id, hp}
	return hp
}
