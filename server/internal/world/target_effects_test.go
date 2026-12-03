package world

import (
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"testing"
	"time"
)

func TestTargetEffectSnapshotIsVisibleAuthoritativeAndClearsOnRemoval(t *testing.T) {
	s, wire := gmWireSession(t, db.Character{ID: 67001, MapID: 60099}, false)
	s.player = RegisterPlayer(*s.char, nil, false, 0, s.out, s.logger)
	defer s.player.Unregister()
	d := &db.SkillDef{SkillID: 33, SkillLevel: 1, KeepSeconds: 30}
	now := time.Now()
	sh := shard(s.char.MapID)
	sh.mu.Lock()
	sh.entities = MapEntities{Mobs: []MapMob{{ID: 67002, CurrentHP: 100, Effects: []MobEffect{{Def: d, endsAt: now.Add(20 * time.Second)}}}}}
	sh.mu.Unlock()
	t.Cleanup(func() { sh.mu.Lock(); sh.entities = MapEntities{}; sh.mu.Unlock() })
	read := func() proto.TargetEffectSnapshot {
		t.Helper()
		select {
		case p := <-wire:
			v, err := proto.DecodeTargetEffects(p)
			if err != nil {
				t.Fatal(err)
			}
			return v
		case <-time.After(time.Second):
			t.Fatal("no native effect snapshot")
			return proto.TargetEffectSnapshot{}
		}
	}
	s.handleTargetEffects(proto.TargetEffectsQuery(2, 67002))
	if len(read().Effects) != 0 || s.effectWatchID != 0 {
		t.Fatal("hidden mob effects leaked")
	}
	s.player.know(viewMob, 67002)
	s.handleTargetEffects(proto.TargetEffectsQuery(2, 67002))
	readMobElement(t, wire, 67002, 0)
	v := read()
	if len(v.Effects) != 1 || v.Effects[0].Skill != 33 || v.Effects[0].Remaining > 20 {
		t.Fatal(v)
	}
	sh.mu.Lock()
	sh.entities.Mobs[0].Effects = nil
	sh.mu.Unlock()
	s.tickTargetEffects(now.Add(time.Second))
	if len(read().Effects) != 0 {
		t.Fatal("cured effect remained visible")
	}
}

func readMobElement(t *testing.T, wire <-chan []byte, id uint32, value uint8) {
	t.Helper()
	timeout := time.After(time.Second)
	for {
		select {
		case frame := <-wire:
			if proto.Op(frame) != proto.GXMobElement {
				continue
			}
			gotID, got, err := proto.DecodeMobElement(frame)
			if err != nil || gotID != id || got != value {
				t.Fatalf("mob element: id=%d element=%d err=%v, want %d/%d", gotID, got, err, id, value)
			}
			return
		case <-timeout:
			t.Fatalf("no update for mob %d element %d", id, value)
		}
	}
}

func TestSelectedMobElementFollowsAIThroughDebuffs(t *testing.T) {
	_, h := luaWorldFixture(t, 33)
	m := h.mob
	m.def.Attrib = 2
	id := m.ID
	s, wire := gmWireSession(t, db.Character{ID: 67003, MapID: h.mapID}, false)
	s.player = RegisterPlayer(*s.char, nil, false, 0, s.out, s.logger)
	defer s.player.Unregister()
	s.player.know(viewMob, id)
	s.handleTargetEffects(proto.TargetEffectsQuery(proto.TargetEffectMob, id))
	readMobElement(t, wire, id, 2)

	m.AggroTarget = 99
	eventOK(t, h, "attacked", 99)
	m.lua.attacked = true
	for range 4 {
		eventOK(t, h, "idle")
	}
	for want := uint8(1); want <= 5; want++ {
		h.now = h.now.Add(121 * time.Second)
		eventOK(t, h, "idle")
		s.tickTargetEffects(h.now)
		readMobElement(t, wire, id, want)
		h.now = h.now.Add(2 * time.Second)
		eventOK(t, h, "idle")
	}

	readEffects := func(want int) {
		t.Helper()
		select {
		case frame := <-wire:
			if proto.Op(frame) != proto.TargetEffects {
				t.Fatalf("expected only the effect snapshot, got opcode %04X", proto.Op(frame))
			}
			got, err := proto.DecodeTargetEffects(frame)
			if err != nil || len(got.Effects) != want {
				t.Fatalf("effect snapshot: got %v, err %v, want %d effects", got, err, want)
			}
		case <-time.After(time.Second):
			t.Fatal("missing effect snapshot")
		}
	}
	m.Effects = []MobEffect{{Def: &db.SkillDef{SkillID: 60011, SkillLevel: 1, TypeDetail: detailNoElement2}, endsAt: h.now.Add(time.Second)}}
	if got := mobCombatOf(m).Attrib; got != 0 {
		t.Fatalf("element removal did not affect damage: %d", got)
	}
	s.tickTargetEffects(h.now)
	readEffects(1)
	h.now = h.now.Add(2 * time.Second)
	tickMobEffects(h.now)
	s.tickTargetEffects(h.now)
	readEffects(0)

	if _, err := h.Call("set_defensive_element", []any{int64(0)}); err != nil {
		t.Fatal(err)
	}
	s.tickTargetEffects(h.now.Add(time.Second))
	readMobElement(t, wire, id, 0)

	eventOK(t, h, "reset")
	s.tickTargetEffects(h.now.Add(2 * time.Second))
	readMobElement(t, wire, id, 2)
}
