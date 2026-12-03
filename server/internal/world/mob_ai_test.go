package world

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

func luaWorldFixture(t testing.TB, code uint8) (*mapShard, *mobAIHost) {
	t.Helper()
	const zone uint16 = 62080
	old := db.MustDefs()
	defs := *old
	defs.Mobs = map[uint16]*db.MobDef{}
	for _, id := range []uint16{2470, 2471, 2472, 2473, 2464, 2465, 2466, 2467, 1967} {
		defs.Mobs[id] = &db.MobDef{MobID: id, Level: 10, MaxHP: 1000, AI: 0, Country: 2, ChaseRange: 20, ChaseStep: 2, ChaseTimeMS: 200, Size: 1}
		defs.Mobs[id].Attacks[0] = db.MobAttack{OK: 1, Range: 3, TimeMS: 2000}
	}
	id := uint16(2470)
	if code == 115 {
		id = 2471
	}
	defs.Mobs[id].AI = code
	db.SetDefsForTest(&defs)
	sh := shard(zone)
	sh.entities = MapEntities{Mobs: []MapMob{NewStaticMob(defs.Mobs[id], id, 100, 100, nil, 0)}}
	m := &sh.entities.Mobs[0]
	m.noTargetUntil = time.Time{}
	tick := &MobCombatTick{}
	h := &mobAIHost{mob: m, shard: sh, mapID: zone, now: time.Now(), tick: tick, players: []PlayerCombatSnapshot{{MapID: zone, CharacterID: 99, Alive: true, PosX: 102, PosZ: 100, Cell: cellFor(102, 100), HP: 500}}}
	t.Cleanup(func() {
		if sh.lua != nil {
			sh.lua.Close()
		}
		realm.shardsMu.Lock()
		delete(realm.shards, zone)
		realm.shardsMu.Unlock()
		db.SetDefsForTest(old)
	})
	return sh, h
}

func TestMobAttackWaitsForFirstChaseAndChecksRetargetedReach(t *testing.T) {
	_, h := luaWorldFixture(t, 0)
	m := h.mob
	m.AggroTarget = 99
	h.players = append(h.players, PlayerCombatSnapshot{CharacterID: 100, Alive: true, PosX: 130, PosZ: 100})
	m.aggro = map[uint32]int64{99: 10, 100: 20}
	h.attack(true, false)
	if len(h.tick.Attacks) != 0 || m.AggroTarget != 100 {
		t.Fatalf("stationary mob attacked the distant aggro leader: %+v", h.tick.Attacks)
	}
	m.nextAttackAt = time.Time{}
	h.players[1].PosX = 106
	h.attack(false, false)
	if len(h.tick.Moves) != 1 || m.positionAt(h.now) != (navPoint{100, 0, 100}) || !m.movingAt(h.now) {
		t.Fatalf("first chase did not start from spawn: %+v", h.tick.Moves)
	}
	arrival := h.now.Add(m.moveDuration)
	h.now = arrival.Add(-time.Millisecond)
	h.attack(false, false)
	if len(h.tick.Attacks) != 0 || len(h.tick.Moves) != 1 {
		t.Fatal("attack or new movement before arrival")
	}
	h.now = arrival
	h.attack(false, false)
	if len(h.tick.Attacks) != 1 || h.tick.Attacks[0].TargetCharacterID != 100 {
		t.Fatalf("aggro leader was not attacked at arrival: %+v", h.tick.Attacks)
	}
}
func TestMobAttacksUseHorizontalReach(t *testing.T) {
	for _, tc := range []struct {
		name string
		x, y float32
		want bool
	}{
		{"above", 102, 100, true},
		{"directly above", 100, 100, true},
		{"below", 102, -100, true},
		{"out of range", 110, 100, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, h := luaWorldFixture(t, 0)
			const skillID = 610
			db.MustDefs().NPCSkills = map[db.SkillKey]*db.SkillDef{
				{SkillID: skillID, Level: 1}: {TypeEffect: 1, AttackRange: 3},
			}
			h.mob.nav = &mobNav{}
			h.players[0].PosX, h.players[0].PosY = tc.x, tc.y
			h.mob.AggroTarget = h.players[0].CharacterID
			h.attack(true, false)
			if got := len(h.tick.Attacks) == 1; got != tc.want {
				t.Fatalf("basic attack queued = %t, want %t", got, tc.want)
			}
			h.tick.Attacks = nil
			h.mob.lua.hold = true
			h.skill(skillID)
			if got := len(h.tick.Attacks) == 1; got != tc.want {
				t.Fatalf("scripted skill queued = %t, want %t", got, tc.want)
			}
		})
	}
}

func eventOK(t *testing.T, h *mobAIHost, event string, args ...any) {
	t.Helper()
	if !h.event(event, args...) {
		t.Fatalf("event %s: %v", event, h.mob.lua.fault)
	}
}

func TestRoutineMobSpellSelection(t *testing.T) {
	_, h := luaWorldFixture(t, 1)
	db.MustDefs().NPCSkills = map[db.SkillKey]*db.SkillDef{
		{SkillID: 610, Level: 1}: {TypeEffect: 1, AttackRange: 8, ResetTimeSeconds: 4},
		{SkillID: 611, Level: 1}: {TypeEffect: 1, AttackRange: 8, ResetTimeSeconds: 6},
	}
	m := h.mob
	m.def.Attacks[1] = db.MobAttack{Type: 610, OK: 1}
	m.def.Attacks[2] = db.MobAttack{Type: 611, OK: 2}
	mods := m.mods()
	check := func(at time.Time, distance float32, cast bool, wantSlot uint8, wantFound, wantDeclined bool, wantRolls int) {
		t.Helper()
		rolls := 0
		slot, found, declined := m.pickAttackSlot(at, &mods, func(_ int, reach float32) bool { return distance <= reach }, func() bool {
			rolls++
			return cast
		})
		if slot != wantSlot || found != wantFound || declined != wantDeclined || rolls != wantRolls {
			t.Fatalf("slot=%d found=%t declined=%t rolls=%d, want %d %t %t %d", slot, found, declined, rolls, wantSlot, wantFound, wantDeclined, wantRolls)
		}
	}

	check(h.now, 2, false, 0, true, true, 1) // Both spells share one roll.
	m.useSlot(0, h.now)
	if !m.slotReadyAt[1].IsZero() || !m.slotReadyAt[2].IsZero() {
		t.Fatal("declining a spell consumed its cooldown")
	}
	castAt := m.nextAttackAt
	check(castAt, 5, true, 2, true, false, 1)
	m.useSlot(2, castAt)
	readyAt := castAt.Add(6 * time.Second)
	if !m.slotReadyAt[2].Equal(readyAt) {
		t.Fatalf("cast cooldown ends at %v, want %v", m.slotReadyAt[2], readyAt)
	}
	check(readyAt.Add(-time.Millisecond), 5, true, 1, true, false, 1)
	check(readyAt, 5, false, 0, false, true, 1) // A caster outside basic range can wait.
	check(readyAt, 10, false, 0, false, false, 0)

	m.def.Attacks[2].OK = 3
	m.CurrentHP = 300
	check(readyAt, 5, false, 2, true, false, 0)
	m.CurrentHP = 500
	check(readyAt, 5, true, 1, true, false, 1)

	h.mob.AggroTarget = h.players[0].CharacterID
	h.skill(611)
	if len(h.tick.Attacks) != 1 || h.tick.Attacks[0].SkillID != 611 {
		t.Fatalf("explicit scripted cast: %+v", h.tick.Attacks)
	}
}

func TestLuaWorldPoliciesAcquireAndRecruit(t *testing.T) {
	for _, code := range []uint8{0, 1, 2, 3, 4, 5, 52, 104} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			sh, h := luaWorldFixture(t, code)
			// A helper with the same template, an aggressive different template, and
			// a reactive different template distinguish the three original help rules.
			caller := sh.entities.Mobs[0]
			for i, ai := range []uint8{0, 1, 0} {
				m := NewStaticMob(db.MustDefs().Mobs[2472], 2472, 103+float32(i), 100, nil, 0)
				m.AI = ai
				if i == 0 {
					m.MobID = caller.MobID
				}
				sh.entities.Mobs = append(sh.entities.Mobs, m)
			}
			h.mob = &sh.entities.Mobs[0]
			eventOK(t, h, "idle")
			acquires := code == 1 || code == 3 || code == 104
			if (h.mob.AggroTarget == 99) != acquires {
				t.Fatalf("AI%d acquisition target=%d", code, h.mob.AggroTarget)
			}
			h.mob.AggroTarget = 99
			h.notifyTarget()
			wants := []bool{code == 2 || code == 5, code == 3 || code == 5, code == 5}
			for i, want := range wants {
				if (sh.entities.Mobs[i+1].AggroTarget == 99) != want {
					t.Fatalf("AI%d helper%d target=%d", code, i, sh.entities.Mobs[i+1].AggroTarget)
				}
			}
			if code == 104 {
				eventOK(t, h, "combat", 100, 0)
				if len(h.tick.Attacks) != 1 {
					t.Fatal("missing Lua source lost native attack")
				}
			}
		})
	}
}
func TestLuaWorldMachineChangesActualCooldownAndStats(t *testing.T) {
	_, h := luaWorldFixture(t, 10)
	for range 3 {
		eventOK(t, h, "idle")
	}
	h.mob.CurrentHP = 400
	eventOK(t, h, "idle")
	if h.mob.lua.speed != 2 {
		t.Fatalf("threshold did not empower mob: %+v", h.mob.lua)
	}
	h.mob.slotReadyAt = [3]time.Time{}
	h.mob.nextAttackAt = time.Time{}
	h.mob.useSlot(0, h.now)
	if got := h.mob.nextAttackAt.Sub(h.now); got != time.Second {
		t.Fatalf("speed2 cooldown=%v", got)
	}
	for name, v := range map[string]float64{"set_damage_multiplier": 2.5, "set_physical_defense_multiplier": 2, "set_attack_speed_multiplier": .5} {
		if _, err := h.Call(name, []any{v}); err != nil {
			t.Fatal(err)
		}
	}
	h.mob.def.Defense = 70
	h.mob.def.ShieldDefense = 10
	combat := mobCombatOf(h.mob)
	if combat.DamageFactor != 2.5 || combat.Guard[0] != 140 || combat.Guard[1] != 150 {
		t.Fatalf("AI factors did not reach combat: %+v", combat)
	}
	h.mob.useSlot(0, h.now)
	if got := h.mob.nextAttackAt.Sub(h.now); got != 4*time.Second {
		t.Fatalf("speed0.5 cooldown=%v", got)
	}
}
func TestLuaWorldControllerInvulnerabilityAndMovement(t *testing.T) {
	sh, h := luaWorldFixture(t, 115)
	for id, code := range map[uint16]uint8{2464: 111, 2465: 114, 2466: 112, 2467: 113} {
		db.MustDefs().Mobs[id].AI = code
	}
	sh.entities.Portals = []MapPortal{{PortalID: 1001, FactionOrPortalID: 1001}}
	players := h.players
	TickMobCombat(players, 64)
	if len(sh.entities.Mobs) != 1 {
		t.Fatal("controller summoned before being hit")
	}
	result, ok := DamageMobFrom(h.mapID, h.mob.ID, 9999, 99)
	if !ok || result.AppliedHP != 0 || result.Killed || sh.entities.Mobs[0].CurrentHP != 1000 {
		t.Fatal("controller lost HP on the triggering hit")
	}
	// The false Exiel stays in place and immortal until it vanishes.
	start := h.mob.point()
	h.mob.AggroTarget = 99
	h.now = time.Now().Add(4 * time.Second)
	eventOK(t, h, "combat", 100, 1)
	runMobAICommands(h.tick)
	if len(sh.entities.Mobs) != 1 || !h.mob.lua.hold {
		t.Fatal("controller acted before five seconds or is not held")
	}
	TickMobCombat(players, 64)
	if sh.entities.Mobs[0].point() != start || sh.entities.Mobs[0].CurrentHP != 1000 {
		t.Fatal("controller moved or lost HP while waiting")
	}
	h.mob = &sh.entities.Mobs[0]
	h.now = time.Now().Add(5 * time.Second)
	eventOK(t, h, "combat", 100, 1)
	runMobAICommands(h.tick)
	if len(sh.entities.Mobs) != 3 || sh.entities.Mobs[0].CurrentHP != 0 {
		t.Fatalf("after five seconds: %d mobs, controller HP %d; want guards and no controller", len(sh.entities.Mobs), sh.entities.Mobs[0].CurrentHP)
	}
	if sh.entities.Mobs[0].point() != start {
		t.Fatal("controller moved before vanishing")
	}
	for i := 1; i <= 2; i++ {
		result, ok := DamageMobFrom(h.mapID, sh.entities.Mobs[i].ID, 1000, 99)
		if !ok || !result.Killed {
			t.Fatalf("guard %d was not killed", i)
		}
		TickMobCombat(players, 64)
		if sh.entities.Portals[0].IsOpen() != (i == 2) {
			t.Fatalf("unexpected portal state after defeating %d guard(s)", i)
		}
	}
}
func TestLuaWorldSplitUsesDeferredSpawnAndRemoval(t *testing.T) {
	sh, h := luaWorldFixture(t, 116)
	h.mob.CurrentHP = 500
	h.mob.AggroTarget = 99
	h.mob.nextAttackAt = h.now.Add(time.Hour)
	eventOK(t, h, "combat", 50, 1)
	if len(sh.entities.Mobs) != 1 {
		t.Fatal("spawned before deadline")
	}
	h.now = h.now.Add(time.Second)
	eventOK(t, h, "combat", 50, 1)
	if len(sh.entities.Mobs) != 1 {
		t.Fatal("mutated mob slice from inside Lua")
	}
	runMobAICommands(h.tick)
	counts := map[uint16]int{}
	for i := range sh.entities.Mobs {
		m := &sh.entities.Mobs[i]
		if m.CurrentHP > 0 {
			counts[m.MobID]++
			if DistanceXZ(m.PosX, m.PosZ, 100, 100) > 15 {
				t.Fatal("spawn did not use caller coordinates")
			}
		}
	}
	if counts[2470] != 0 || counts[2472] != 1 || counts[2473] != 2 {
		t.Fatalf("split result=%v", counts)
	}
	if sh.entities.Mobs[0].corpseGone || sh.entities.Mobs[0].diedAt.IsZero() {
		t.Fatal("removal skipped native death lifetime")
	}
}
func TestLuaWorldPortalAndStaleGeneration(t *testing.T) {
	sh, h := luaWorldFixture(t, 111)
	sh.entities.Portals = []MapPortal{{PortalID: 1001, FactionOrPortalID: 5}, {PortalID: 1002, FactionOrPortalID: 5}}
	eventOK(t, h, "death", 0)
	runMobAICommands(h.tick)
	if sh.entities.Portals[0].FactionOrPortalID != 0 || sh.entities.Portals[1].FactionOrPortalID != 5 {
		t.Fatal("death opened wrong portals")
	}
	sh.entities.Portals[0].FactionOrPortalID = 5
	eventOK(t, h, "death", 0)
	h.mob.resetAI()
	runMobAICommands(h.tick)
	if sh.entities.Portals[0].FactionOrPortalID != 5 {
		t.Fatal("old generation changed portal after respawn")
	}
}
func TestLuaWorldSummonAttackMaskAndSpeechPackets(t *testing.T) {
	sh, h := luaWorldFixture(t, 0)
	eventOK(t, h, "idle")
	if _, err := h.Call("summon_legacy", []any{int64(1967), float64(10), int64(1), int64(0)}); err != nil {
		t.Fatal(err)
	}
	runMobAICommands(h.tick)
	m := &sh.entities.Mobs[1]
	mh := &mobAIHost{mob: m, shard: sh, mapID: h.mapID, now: h.now, tick: h.tick}
	if !m.ensureAI(mh) || m.lua.mask != 1 {
		t.Fatal("summon lost original attack mask during initialization")
	}
	for _, indexed := range []bool{false, true} {
		frame := buildMobAIMessage(123, 6401, "Hola", indexed)
		speech, err := proto.DecodeMobSpeech(frame[2:])
		if err != nil || speech.MobID != 123 {
			t.Fatalf("native speech: %+v %v", speech, err)
		}
		if indexed && speech.MessageID != 6401 || !indexed && speech.Text != "Hola" {
			t.Fatalf("wrong speech payload: %+v", speech)
		}
	}
}
func BenchmarkLuaWorldIdle(b *testing.B) {
	_, h := luaWorldFixture(b, 0)
	if !h.mob.ensureAI(h) {
		b.Fatal(h.mob.lua.fault)
	}
	b.ResetTimer()
	b.ReportAllocs()
	for range b.N {
		if !h.event("idle") {
			b.Fatal(h.mob.lua.fault)
		}
	}
}

func TestLuaWorldAI16RecruitsAtArrivalOrResumesAlone(t *testing.T) {
	for _, tc := range []struct {
		name string
		ally bool
	}{
		{"ally outside player radius", true},
		{"no ally", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sh, h := luaWorldFixture(t, 16)
			if tc.ally {
				ally := db.MustDefs().Mobs[2473]
				sh.entities.Mobs = append(sh.entities.Mobs, NewStaticMob(ally, 2473, 107, 100, nil, 0))
			}
			h.mob = &sh.entities.Mobs[0]
			h.players[0].PosX = 98
			h.mob.AggroTarget = 99
			eventOK(t, h, "attacked", 99)
			h.mob.lua.attacked = true
			for range 5 {
				h.now = h.now.Add(time.Second)
				eventOK(t, h, "idle")
			}
			h.mob.CurrentHP = 190
			h.tick.Attacks = nil
			furthestX := h.mob.PosX
			for range 30 {
				h.now = h.now.Add(time.Second)
				eventOK(t, h, "idle")
				furthestX = max(furthestX, h.mob.PosX)
			}
			if tc.ally && (furthestX < 106.9 || sh.entities.Mobs[1].AggroTarget != 99) {
				t.Fatalf("AI 16 did not recruit at the arrival point: x=%.2f target=%d", furthestX, sh.entities.Mobs[1].AggroTarget)
			}
			if !tc.ally && (furthestX != 100 || len(h.tick.Attacks) < 2) {
				t.Fatalf("AI 16 did not stay and keep attacking alone: x=%.2f attacks=%d", furthestX, len(h.tick.Attacks))
			}
		})
	}
}

func TestLuaWorldAI17PausesAttacksForFiveSeconds(t *testing.T) {
	_, h := luaWorldFixture(t, 17)
	h.mob.AggroTarget = 99
	eventOK(t, h, "attacked", 99)
	h.mob.lua.attacked = true
	tick := func() int {
		h.mob.nextAttackAt = time.Time{}
		h.tick.Attacks = nil
		eventOK(t, h, "idle")
		return len(h.tick.Attacks)
	}
	for range 3 {
		tick()
	}
	if tick() == 0 {
		t.Fatal("AI 17 did not attack before reaching half health")
	}
	h.mob.CurrentHP = 500
	start := h.now
	for elapsed := time.Duration(0); elapsed < 5*time.Second; elapsed += time.Second {
		h.now = start.Add(elapsed)
		if tick() != 0 {
			t.Fatalf("AI 17 attacked %s into the five-second pause", elapsed)
		}
	}
	h.now = start.Add(5 * time.Second)
	if tick() != 1 {
		t.Fatal("AI 17 did not resume attacking after five seconds")
	}
}

func TestLuaWorldAI19RecruitsAtEscapeOrigin(t *testing.T) {
	sh, h := luaWorldFixture(t, 19)
	ally := db.MustDefs().Mobs[2473]
	sh.entities.Mobs = append(sh.entities.Mobs,
		NewStaticMob(ally, 2473, 104, 100, nil, 0),
		NewStaticMob(ally, 2473, 125, 100, nil, 0),
	)
	h.mob = &sh.entities.Mobs[0]
	h.mob.AggroTarget = 99
	eventOK(t, h, "attacked", 99)
	h.mob.lua.attacked = true
	for range 2 {
		eventOK(t, h, "idle")
	}
	h.players[0].PosX = 125
	h.mob.CurrentHP = 100
	h.now = h.now.Add(time.Second)
	eventOK(t, h, "idle")
	if sh.entities.Mobs[1].AggroTarget != 99 || sh.entities.Mobs[2].AggroTarget != 0 {
		t.Fatalf("AI 19 recruited the wrong mobs: near origin=%d near player=%d",
			sh.entities.Mobs[1].AggroTarget, sh.entities.Mobs[2].AggroTarget)
	}

	// The player is still within the home leash, but beyond it from the fleeing mob.
	h.mob.setPoint(navPoint{79, 0, 100})
	h.mob.moveDuration = 0
	h.refreshTarget()
	if !h.mob.returningHome || h.mob.AggroTarget != 0 {
		t.Fatal("AI 19 kept its target beyond the movement leash")
	}
}

func TestLuaWorldAI31ClearsStrengthOnEncounterReset(t *testing.T) {
	_, h := luaWorldFixture(t, 31)
	h.mob.AggroTarget = 99
	eventOK(t, h, "attacked", 99)
	h.mob.lua.attacked = true
	for range 110 {
		h.now = h.now.Add(time.Second)
		tickMobCombat(h.now, h.players, 64)
		if h.mob.lua.damage == 2.5 {
			break
		}
	}
	if h.mob.lua.damage != 2.5 {
		t.Fatal("Alcarian never entered its strength phase")
	}
	h.players[0].Invisible = true
	for range 3 {
		h.now = h.now.Add(time.Second)
		tickMobCombat(h.now, h.players, 64)
	}
	if h.mob.lua.damage != 1 || h.mob.returningHome || h.mob.AggroTarget != 0 {
		t.Fatalf("Alcarian did not reset cleanly: damage=%v home=%t target=%d",
			h.mob.lua.damage, h.mob.returningHome, h.mob.AggroTarget)
	}
}

func TestLuaWorldAI32ClearsRecoveryOnEncounterReset(t *testing.T) {
	_, h := luaWorldFixture(t, 32)
	h.mob.AggroTarget = 99
	eventOK(t, h, "attacked", 99)
	h.mob.lua.attacked = true
	for range 320 {
		h.now = h.now.Add(time.Second)
		tickMobCombat(h.now, h.players, 64)
		if h.mob.lua.defense == .55 {
			break
		}
	}
	if h.mob.lua.defense != .55 || h.mob.lua.recovery != .35 || !h.mob.lua.recoverEnabled {
		t.Fatal("Blizabeth never entered the special recovery phase")
	}
	h.players[0].Invisible = true
	h.now = h.now.Add(time.Second)
	tickMobCombat(h.now, h.players, 64)
	if h.mob.lua.defense != 1 || h.mob.lua.recovery != 1 || h.mob.lua.recoverEnabled {
		t.Fatal("Blizabeth kept special recovery modifiers after losing combat")
	}
}

func TestLuaWorldAI34ClearsHitCountAfterDisengage(t *testing.T) {
	_, h := luaWorldFixture(t, 34)
	h.mob.AggroTarget = 99
	h.mob.aggro = map[uint32]int64{99: 100}
	eventOK(t, h, "attacked", 99)
	h.mob.lua.attacked = true
	for range 255 {
		h.now = h.now.Add(time.Second)
		tickMobCombat(h.now, h.players, 64)
		if h.mob.lua.counting {
			break
		}
	}
	if !h.mob.lua.counting {
		t.Fatal("Cryptic One did not start counting hits")
	}
	if _, ok := DamageMobFrom(h.mapID, h.mob.ID, 1, 99); !ok || h.mob.lua.hits != 1 {
		t.Fatal("Cryptic One did not record the incoming hit")
	}
	h.players[0].Invisible = true
	h.now = h.now.Add(time.Second)
	tickMobCombat(h.now, h.players, 64)
	if h.mob.lua.counting || h.mob.lua.hits != 0 {
		t.Fatal("Cryptic One kept the previous encounter's hit count")
	}
}

func TestLuaWorldCatalogRunsWithRealPrimitives(t *testing.T) {
	codes := []uint8{104, 111, 112, 113, 114, 115, 116, 117, 118}
	for code := uint8(0); code <= 36; code++ {
		codes = append(codes, code)
	}
	for _, code := range codes {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			_, h := luaWorldFixture(t, code)
			db.MustDefs().Mobs[1703] = &db.MobDef{MobID: 1703, MaxHP: 1000, Level: 10, Country: 2}
			h.mob.aggro = map[uint32]int64{99: 100}
			h.mob.AggroTarget = 99
			eventOK(t, h, "attacked", 99)
			h.notifyTarget()
			for i := range 100 {
				h.now = h.now.Add(5 * time.Second)
				h.mob.CurrentHP = uint32(1000 - i*9)
				h.mob.nextAttackAt = h.now.Add(time.Second)
				eventOK(t, h, "idle")
				eventOK(t, h, "combat", int(h.mob.CurrentHP/10), i)
			}
			eventOK(t, h, "death", 100)
			eventOK(t, h, "reset")
		})
	}
}
func TestLuaWorldRecoveryHonorsStatusAndDeadline(t *testing.T) {
	_, h := luaWorldFixture(t, 0)
	h.mob.CurrentHP = 500
	h.mob.def.RecoverValue = 100
	h.mob.returningHome = true
	eventOK(t, h, "idle")
	if h.mob.CurrentHP != 500 {
		t.Fatal("return-home recovery bypassed native idle guard")
	}
	h.mob.returningHome = false
	eventOK(t, h, "idle")
	if h.mob.CurrentHP != 600 {
		t.Fatal("idle recovery did not apply")
	}
	eventOK(t, h, "idle")
	if h.mob.CurrentHP != 600 {
		t.Fatal("recovery ignored five-second deadline")
	}
	h.now = h.now.Add(5 * time.Second)
	eventOK(t, h, "idle")
	if h.mob.CurrentHP != 700 {
		t.Fatal("recovery did not resume at deadline")
	}
}

func TestMobInterruptsIdleWalkOnFirstCombatTick(t *testing.T) {
	for _, tc := range []struct {
		name    string
		targetX float32
		miss    bool
		cast    bool
	}{
		{name: "hit starts chase", targetX: 90},
		{name: "hit in reach stops and attacks", targetX: 101, cast: true},
		{name: "skill miss starts chase", targetX: 90, miss: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, h := luaWorldFixture(t, 0)
			m := h.mob
			m.event, m.spawnHeightKnown = &eventActor{}, true
			m.def.NormalStep, m.def.NormalTimeMS = 10, 20000
			h.players[0].PosX = tc.targetX
			h.players[0].Cell = cellFor(tc.targetX, h.players[0].PosZ)
			m.moveTo(h.mapID, time.Now().Add(-2*time.Second), navPoint{112, 0, 100}, mobMotionWalk)
			if !m.movingAt(time.Now()) || !m.idleWalk {
				t.Fatal("fixture has no active idle walk")
			}
			user := h.players[0].CharacterID
			if tc.miss {
				recordMobAIMiss(h.mapID, m.ID, user)
			} else {
				if _, ok := DamageMobFrom(h.mapID, m.ID, 1, user); !ok {
					t.Fatal("hit failed")
				}
				AddMobAggro(h.mapID, m.ID, user, 1)
			}
			tick := TickMobCombat(h.players, 10)
			if len(tick.Moves) != 1 || (len(tick.Attacks) == 1) != tc.cast || m.AggroTarget != user {
				t.Fatalf("first combat tick: moves=%d attacks=%d target=%d", len(tick.Moves), len(tick.Attacks), m.AggroTarget)
			}
			move, err := proto.DecodeMobMove(tick.Moves[0].Move[2:])
			if err != nil {
				t.Fatal(err)
			}
			if tc.cast {
				if move.DurationMS != 0 || move.X <= 100 || move.X >= 112 {
					t.Fatalf("stop should use the position reached during the walk: %+v", move)
				}
			} else if move.Motion != mobMotionRun || move.DurationMS == 0 || m.moveFrom[0] <= 100 || m.moveFrom[0] >= 112 || move.X >= m.moveFrom[0] {
				t.Fatalf("chase did not start from the interrupted walk: from=%v move=%+v", m.moveFrom, move)
			}
		})
	}
}

func TestFreezingFSMAcquiresByProximityAndUsesNativeIdleCadence(t *testing.T) {
	_, h := luaWorldFixture(t, 36)
	db.MustDefs().NPCSkills = map[db.SkillKey]*db.SkillDef{
		{SkillID: 174, Level: 1}: {TypeEffect: 1, AttackRange: 8},
	}
	var casts []time.Duration
	for elapsed := time.Duration(0); elapsed <= 9*time.Second; elapsed += mobNavigationTick {
		tick := tickMobCombat(h.now.Add(elapsed), h.players, 10)
		if elapsed == time.Second && (h.mob.AggroTarget != h.players[0].CharacterID || h.mob.lua.attackedCount != 0) {
			t.Fatal("Freezing did not acquire the nearby player before any incoming attack")
		}
		for _, attack := range tick.Attacks {
			if attack.SkillID == 174 {
				casts = append(casts, elapsed)
			}
		}
	}
	want := []time.Duration{3 * time.Second, 5 * time.Second, 7 * time.Second, 9 * time.Second}
	if !slices.Equal(casts, want) {
		t.Fatalf("skill 174 cast times = %v, want %v", casts, want)
	}
}

func TestGenericMobRespectsSpawnAcquisitionDelay(t *testing.T) {
	_, h := luaWorldFixture(t, 1)
	h.mob.noTargetUntil = h.now.Add(5 * time.Second)
	tickMobCombat(h.now, h.players, 10)
	if h.mob.AggroTarget != 0 {
		t.Fatal("generic mob acquired before its spawn delay")
	}
	tickMobCombat(h.mob.noTargetUntil, h.players, 10)
	if h.mob.AggroTarget != h.players[0].CharacterID {
		t.Fatal("generic mob did not acquire when its spawn delay expired")
	}
}

func TestFreezingReacquiresByProximityAfterKillingPlayer(t *testing.T) {
	_, h := luaWorldFixture(t, 36)
	db.MustDefs().NPCSkills = map[db.SkillKey]*db.SkillDef{
		{SkillID: 174, Level: 1}: {TypeEffect: 1, AttackRange: 8},
	}
	for i := range 4 {
		tickMobCombat(h.now.Add(time.Duration(i)*time.Second), h.players, 10)
	}
	if h.mob.AggroTarget != h.players[0].CharacterID {
		t.Fatal("boss did not acquire the first player")
	}
	// The boss kills the target. This is the same cleanup used by afterMobDamage.
	h.players[0].Alive = false
	ClearMobAggro(h.mapID, h.mob.ID, h.players[0].CharacterID)
	next := h.players[0]
	next.CharacterID++
	next.Alive = true
	h.players = append(h.players, next)
	var retaliated bool
	for i := 4; i <= 10; i++ {
		tick := tickMobCombat(h.now.Add(time.Duration(i)*time.Second), h.players, 10)
		for _, attack := range tick.Attacks {
			if attack.TargetCharacterID == next.CharacterID {
				retaliated = true
			}
		}
	}
	if h.mob.AggroTarget != next.CharacterID || !retaliated || h.mob.lua.attackedCount != 0 {
		t.Fatalf("boss did not restart combat on proximity alone: target=%d attacked=%t", h.mob.AggroTarget, retaliated)
	}
}

func TestSacraGuardPortalKeepsCurrentFloor(t *testing.T) {
	oldConfig := mapConfig
	mapConfig.Zones = map[uint16]ZoneConfig{65: {CreateType: partyCreateType}}
	t.Cleanup(func() { mapConfig = oldConfig })
	const instance = 62081
	realm.instanceMu.Lock()
	realm.instanceMaps[instance] = 65
	realm.instanceMu.Unlock()
	t.Cleanup(func() {
		realm.instanceMu.Lock()
		delete(realm.instanceMaps, instance)
		realm.instanceMu.Unlock()
	})
	data, err := loadSvmapFile(65, "../../data/maps/65.svmap", &db.Defs{})
	if err != nil {
		t.Fatal(err)
	}
	for _, zone := range []uint16{65, instance} {
		t.Run(fmt.Sprint(zone), func(t *testing.T) {
			sh := shard(zone)
			t.Cleanup(func() {
				realm.shardsMu.Lock()
				delete(realm.shards, zone)
				realm.shardsMu.Unlock()
			})
			sh.entities.Portals = slices.Clone(data.entities.Portals)
			sh.entities.Mobs = []MapMob{
				{ID: 1, MobID: 2464, aiSummoned: true},
				{ID: 2, MobID: 2465, aiSummoned: true, CurrentHP: 1},
			}
			sh.aiCommands = []mobAICommand{{kind: "portal", id: 1001, owner: 1}}
			runMobAICommands(&MobCombatTick{})
			portal, ok := FindPortalByIndex(zone, 1)
			if !ok || portal.IsOpen() {
				t.Fatal("first guard opened the portal")
			}
			sh.entities.Mobs[1].CurrentHP = 0
			sh.aiCommands = []mobAICommand{{kind: "portal", id: 1001, owner: 2}}
			runMobAICommands(&MobCombatTick{})
			s := &Session{char: &db.Character{MapID: zone, Level: 60}}
			index := uint8(1)
			portal, ok = s.usablePortal(0, 0, 0, &index)
			if !ok || s.portalGate(portal.TargetMapID) != 0 || s.destinationZone(portal.TargetMapID) != zone {
				t.Fatalf("open portal did not stay on its floor: %+v", portal)
			}
		})
	}
}
