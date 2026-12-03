package world

import (
	"github.com/Spelunkern/Shaiya-GX/internal/skillrange"
	"time"

	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
)

// Skill attacks on mobs as CUser::SkillAttackSelect / SkillAttackRange /
// SkillAttackRangeSelect and CUser::AttackMob(skill) (0x0044fd90) run
// them. Packets: 0x0517 first hit, 0x0518 drain (detail 27, three heal
// words appended), 0x0519 later and area hits, 0x0511 result 4 announces
// an area skill, 0x051A the skill's AddDamage. Result byte: 0 normal,
// 1 critical, 3 miss.

const (
	opSkillDrain   packet.Opcode = 0x0518
	opSkillOther   packet.Opcode = 0x0519
	resultAnnounce               = 4

	detailAttack     = 21
	detailMulti      = 22
	detailSacrifice  = 23
	detailNoElement  = 24
	detailDrain      = 27
	typeEffectAttack = 1
	typeEffectHeal   = 2
	typeEffectDebuff = 3
	typeEffectBuff   = 4
)

// skillCost is CUser::UseSkill's cost: the reduction is a percentage of
// the cost; a cost of 1 spends the whole pool.
func skillCost(cost uint16, reduction int32, pool uint32) uint32 {
	if cost == 1 {
		return pool
	}
	discount := int32(float64(float32(cost)) / 100 * float64(float32(reduction)))
	return uint32(max(int32(cost)-discount, 0))
}

func (s *Session) skillCosts(def *db.SkillDef, st *CharacterStats) (sp, mp uint32) {
	return skillCost(def.SPCost, st.SPCostCut, st.CurrentSP), skillCost(def.MPCost, st.MPCostCut, st.CurrentMP)
}

// skillAttack runs an attack skill (TypeEffect 1) or a debuff (3) on mobs.
func (s *Session) skillAttack(k db.CharacterSkill, def *db.SkillDef, target uint32, castPos *[2]float32, stats CharacterStats) {
	ch := s.char
	if def.TypeDetail < detailAttack || def.TypeDetail > detailDrain {
		if !def.MobSkill && def.TypeEffect == typeEffectAttack {
			s.log.Printf("GX Server World rejected skill use: attack detail %d not modeled skill_id=%d", def.TypeDetail, k.SkillID)
			return
		}
	}
	if stats.Disabled[def.Kind] > 0 {
		s.log.Printf("GX Server World rejected skill use: category %d disabled skill_id=%d", def.Kind, k.SkillID)
		return
	}
	var center *MapMob
	if def.TargetType != targetTypeEnemiesNearCaster {
		mob, ok := MobByID(ch.MapID, target)
		if !ok || mob.CurrentHP == 0 {
			return
		}
		if mobFriendly(db.MustDefs().Mobs[mob.MobID], s.faction) {
			s.sendSkillMessage(k.SkillID, 317)
			return
		}
		if !s.mobSkillReach(&mob, def, castPos != nil) {
			s.sendMobSkillRangeFailure(k, &mob)
			return
		}
		center = &mob
	}
	if center != nil && !s.beginStinger(def, [3]float32{center.PosX, center.PosY, center.PosZ}) {
		return
	}
	sp, mp := s.skillCosts(def, &stats)
	s.breakCombatForm()
	s.breakStealth()
	s.startCooldown(k, def, castPos != nil)
	s.spendDelta(mp, sp)
	s.persist()
	s.send(buildSkillUsedSpMp(sp, mp), "0x050C skill used sp/mp")
	s.log.Printf("GX Server World skill use skill_id=%d level=%d effect=%d detail=%d target_type=%d kind=%d",
		k.SkillID, k.Level, def.TypeEffect, def.TypeDetail, def.TargetType, def.Kind)

	switch def.TargetType {
	case targetTypeEnemiesNearCaster, targetTypeEnemiesNearTarget:
		x, y, z, announced := ch.PosX, ch.PosY, ch.PosZ, uint32(0)
		if center != nil {
			x, y, z, announced = center.PosX, center.PosY, center.PosZ, center.ID
		}
		sendNear(ch.MapID, ch.PosX, ch.PosZ, CombatRadius,
			buildSkillUseResult(packet.SkillUseNoTarget, resultAnnounce, ch.ID, announced, k.SkillID, k.Level, 0, 0, 0), "0x0511 area skill")
		// Area skills skip drain; within ApplyRange inclusive.
		if def.TypeDetail == detailDrain {
			return
		}
		// Around a mob (TargetType 7) the hostile users are hit first
		// (SkillAttackRangeSelect 0x00450f70); 0x0517 around the caster
		// reaches mobs only.
		if def.TargetType == targetTypeEnemiesNearTarget {
			s.areaUserHits(def, k, x, y, z)
		}
		for _, id := range s.skillMobsWithin(x, y, z, float32(def.ApplyRange)) {
			s.skillStrike(id, def, k, false)
		}
	default:
		if def.TypeDetail == detailMulti {
			sendNear(ch.MapID, center.PosX, center.PosZ, CombatRadius,
				buildSkillUseResult(packet.SkillUse, resultAnnounce, ch.ID, center.ID, k.SkillID, k.Level, 0, 0, 0), "0x0517 multi-hit skill")
		}
		s.skillStrike(center.ID, def, k, true)
	}
	s.afterSkillStrikes(def)
}

// skillStrike is one target of a skill: detail 22 hits MultiAttack times,
// stopping when the mob or the caster dies.
func (s *Session) skillStrike(target uint32, def *db.SkillDef, k db.CharacterSkill, first bool) {
	if def.TypeDetail == detailMulti {
		for i := uint8(0); i < def.MultiAttack; i++ {
			if !s.skillHit(target, def, k, false) || s.char.CurrentHP == 0 {
				return
			}
		}
		return
	}
	s.skillHit(target, def, k, first)
}

// Detail 23 pays the caster's entire HP once after an accepted attack
// resolves, including a miss. EP4.5 does this after the target loop at 0x451484.
func (s *Session) afterSkillStrikes(def *db.SkillDef) {
	ch := s.char
	if def.TypeDetail != detailSacrifice || s.dead || ch.CurrentHP == 0 {
		return
	}
	s.cancelMove()
	s.cancelTravelCast()
	s.breakStealth()
	ch.CurrentHP = 0
	s.damageLedger = nil // CDamage::Reset
	s.persist()
	refreshed := s.stats()
	s.send(buildCurrentHitpoints(&refreshed), "0x0521 current hp after sacrifice")
	s.broadcastNear(buildCharacterDeathState(ch.ID), "0x051C character death state", true)
	s.broadcastNear(buildCharacterDeath(ch.ID, deathTypeMob, ch.ID), "0x0504 character death", true)
	if s.player != nil {
		s.player.SetAlive(false)
		duelLeave(s.player, 3, true) // PvPChkLeaveByDeath
		guildDuelLeave(s.player, nil, 3)
	}
	s.dead, s.autoAttack, s.cast = true, false, nil
	s.pendingSkill = nil
	s.clearBuffsOnDeath()
	s.log.Printf("GX Server World character sacrificed itself character_id=%d", ch.ID)
}

func (s *Session) skillMobsWithin(x, y, z, r float32) []uint32 {
	var out []uint32
	now := time.Now()
	for _, m := range EntitiesOnMap(s.char.MapID).Mobs {
		if m.CurrentHP > 0 && s.skillAreaContains(skillrange.Position{x, y, z}, skillrange.Position(m.positionAt(now)), r) {
			out = append(out, m.ID)
		}
	}
	return out
}

// skillHit is CUser::AttackMob with a skill. It returns whether the mob is
// still alive.
func (s *Session) skillHit(target uint32, def *db.SkillDef, k db.CharacterSkill, first bool) bool {
	ch := s.char
	mob, ok := MobByID(ch.MapID, target)
	if !ok || mob.CurrentHP == 0 {
		return false
	}
	md := db.MustDefs().Mobs[mob.MobID]
	if md == nil || mobFriendly(md, s.faction) {
		return false
	}
	s.breakStealth()
	stats := s.stats()
	mc, _ := MobCombatByID(ch.MapID, target)
	drain := first && def.TypeDetail == detailDrain
	op := opSkillOther
	switch {
	case drain:
		op = opSkillDrain
	case first:
		op = packet.SkillUse
	}
	lapisDebuff := s.itemAttacking && def.TypeEffect == typeEffectDebuff
	SetMobAggro(ch.MapID, target, ch.ID)
	s.lastCombatAt = time.Now()
	if !playerSkillHits(&stats, &mc, md, def) {
		recordMobAIMiss(ch.MapID, mob.ID, ch.ID)
		if lapisDebuff {
			return true
		}
		s.log.Printf("GX Server World skill miss skill_id=%d level=%d mob_global_id=%d mob_id=%d", k.SkillID, k.Level, mob.ID, mob.MobID)
		frame := buildSkillUseResult(op, attackResultMiss, ch.ID, mob.ID, k.SkillID, k.Level, 0, 0, 0)
		if drain {
			frame = buildSkillDrainResult(attackResultMiss, ch.ID, mob.ID, k.SkillID, k.Level, [3]uint16{}, [3]uint16{})
		}
		sendNear(ch.MapID, mob.PosX, mob.PosZ, CombatRadius, frame, "skill use (miss)")
		return true
	}
	current := damagePools{mob.CurrentHP}
	maximum := damagePools{mob.MaxHP}
	damage, crit := playerSkillDamage(&stats, &mc, def, current, maximum)
	r, ok := DamageMobFrom(ch.MapID, target, uint32(max(damage[0], 0)), ch.ID)
	if !ok {
		return false
	}
	AddMobAggro(ch.MapID, target, ch.ID, hitAggro(&stats, def.Aggro))
	code := uint8(attackSuccessNormal)
	if crit {
		code = attackResultCritical
	}
	dealt := [3]uint16{r.DamageHP}
	frame := buildSkillUseResult(op, code, ch.ID, r.Mob.ID, k.SkillID, k.Level, dealt[0], 0, 0)
	if drain {
		// A monster has only an HP pool. Fixed SP/MP drains still restore the
		// spell's amount to the caster on each hit without debiting the monster.
		var mpDrain, spDrain uint32
		if def.DamageType < 3 {
			mpDrain, spDrain = uint32(max(damage[2], 0)), uint32(max(damage[1], 0))
		}
		hp, mp, sp := s.healDelta(uint32(dealt[0]), mpDrain, spDrain)
		frame = buildSkillDrainResult(code, ch.ID, r.Mob.ID, k.SkillID, k.Level, dealt,
			[3]uint16{uint16(min(hp, 65535)), uint16(min(sp, 65535)), uint16(min(mp, 65535))})
		s.persist()
	}
	if !lapisDebuff {
		sendNear(ch.MapID, r.Mob.PosX, r.Mob.PosZ, CombatRadius, frame, "skill use")
	}
	if drain {
		st := s.stats()
		s.send(buildCurrentHitpoints(&st), "0x0521 current hp after drain")
	}
	alive := s.resolveMobDamage(&r)
	if alive && !drain && def.AddDamageHP != 0 {
		add := extraSkillDamage(def, 100-mobLevelPenalty(stats.Level, mc.Level))
		if x, ok := DamageMobFrom(ch.MapID, target, add[0], ch.ID); ok {
			w := packet.New(packet.SkillExtraDamage)
			w.U32(ch.ID)
			w.U32(x.Mob.ID)
			w.U16(k.SkillID)
			w.U8(k.Level)
			w.U16(x.DamageHP)
			w.U16(0)
			w.U16(0)
			sendNear(ch.MapID, x.Mob.PosX, x.Mob.PosZ, CombatRadius, w.MustFinish(), "0x051A skill extra damage")
			alive = s.resolveMobDamage(&x)
		}
	}
	// TypeEffect 3 leaves the skill on the mob (CMob::AddApplySkill).
	if alive && def.TypeEffect == typeEffectDebuff {
		if speed, ok := ApplyMobEffect(ch.MapID, target, ch.ID, def); ok {
			if lapisDebuff {
				sendNear(ch.MapID, r.Mob.PosX, r.Mob.PosZ, CombatRadius, frame, "skill use")
			}
			if speed != nil {
				sendNear(ch.MapID, r.Mob.PosX, r.Mob.PosZ, BroadcastRadius, speed, "0x0609 mob speed")
			}
		}
	}
	if alive {
		s.gemCastsOnMob(target, weaponGemSkills(s.items)) // AttackItemOption(CMob); a gem cast skips it
	}
	return alive
}

// buildSkillDrainResult (0x0518): the 0x0517 layout plus the healed
// HP/SP/MP.
func buildSkillDrainResult(result uint8, sender, target uint32, skillID uint16, level uint8, damage, healed [3]uint16) []byte {
	return buildDrainPacket(opSkillDrain, result, sender, target, skillID, level, damage, healed)
}

// buildDrainPacket is the drain layout shared by 0x0518 (on a mob) and
// 0x0512 (on a user).
func buildDrainPacket(op packet.Opcode, result uint8, sender, target uint32, skillID uint16, level uint8, damage, healed [3]uint16) []byte {
	w := packet.New(op)
	w.U8(result)
	w.U32(sender)
	w.U32(target)
	w.U16(skillID)
	w.U8(level)
	for _, v := range damage {
		w.U16(v)
	}
	for _, v := range healed {
		w.U16(v)
	}
	return w.MustFinish()
}

// inSkillRange checks launch reach, including mob size and body allowance,
// current height and line of sight. Release grace is reserved for prepared casts.
func (s *Session) inSkillRange(m *MapMob, def *db.SkillDef, st *CharacterStats) bool {
	return s.mobSkillReach(m, def, false)
}

// clearBuffsOnDeath is CUser::ClearApplySkillByDeath: every active skill
// ends except those with FixRange set.
func (s *Session) clearBuffsOnDeath() {
	s.clearOxygen()
	s.statusItemProtection = 0
	s.endMyShop()
	s.deathLoss = s.deathExpLoss()
	duelDeath := s.duelDeathMark
	if duelDeath {
		// A lost duel (m_nVehicleStatus -1): no EXP loss, and
		// skills above 200 (except NPC skills) stay.
		s.deathLoss, s.duelDeathMark = -1, false
	}
	s.startRebirthTimer()
	kept := s.buffs[:0]
	var removed []uint32
	var gone []ActiveBuff
	for _, b := range s.buffs {
		if b.MapCurse || (duelDeath && b.SkillID > 200 && b.SkillLevel != db.NPCSkillWireLevel) {
			kept = append(kept, b)
			continue
		}
		if d := db.MustDefs().EffectSkill(b.SkillID, b.SkillLevel); d != nil && d.KeepOnDeath {
			kept = append(kept, b)
			continue
		}
		removed = append(removed, b.ID)
		gone = append(gone, b)
	}
	s.buffs = kept
	if s.player != nil {
		s.player.setBattlefieldRunes(s.buffs)
	}
	s.syncVisibility()
	for _, id := range removed {
		w := packet.New(packet.BuffRemove)
		w.U32(id)
		s.send(w.MustFinish(), "0x050E buff removed by death")
	}
	for _, b := range gone {
		s.partyEffect(false, b.SkillID, b.SkillLevel)
	}
	if len(removed) > 0 {
		s.sendBuffStats("after death")
	}
}
