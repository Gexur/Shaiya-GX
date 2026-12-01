package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

func TestSkillFacingWaitsForServerBetweenCasts(t *testing.T) {
	a := inputApp()
	a.state.SelfID, a.state.Target = 1, 3
	a.state.Entities[2] = &game.Entity{ID: 2, Kind: game.KindMob, Z: 3}
	a.state.Entities[3] = &game.Entity{ID: 3, Kind: game.KindMob, X: 3}
	a.state.Skills[1] = proto.LearnedSkill{Number: 1, ID: 7, Level: 1}
	a.state.Skills[2] = proto.LearnedSkill{Number: 2, ID: 8, Level: 1}
	a.skillDefs[sdata.SkillKey{ID: 7, Level: 1}] = sdata.Skill{AttackRange: 5, ReadyTime: 4}
	a.skillDefs[sdata.SkillKey{ID: 8, Level: 1}] = sdata.Skill{AttackRange: 5, ReadyTime: 4}
	arc, err := archive.OpenDirectory(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// The actor needs an asset store, but this test only inspects its facing.
	a.wv.self, _ = scene.BuildCharacter(scene.NewAssets(arc), scene.Appearance{}, "000_normal")
	previous, next := render.V3{0, 0, 1}, render.V3{1, 0, 0}
	a.wv.facing = previous

	// World can re-enable skill input before the previous cast's result arrives.
	a.state.Self.Speed = &proto.CharacterSpeed{Attack: 9}
	if a.approachSkillPacket(proto.UseSkillPacket(2, 3, false)) {
		t.Fatal("in-range skill unexpectedly required approach")
	}
	if a.wv.facing != previous {
		t.Fatalf("request turned before the previous release: %v", a.wv.facing)
	}
	a.state.LastSkill = proto.SkillResult{Source: 1, Target: 2, ID: 7, Level: 1}
	a.confirmedAnimation(proto.NewWriter(proto.SkillUse).Bytes())
	if a.wv.facing != previous {
		t.Fatalf("previous release changed heading: %v", a.wv.facing)
	}
	a.state.LastCast = proto.SkillCast{Source: 1, Target: 3, ID: 8, Level: 1}
	a.confirmedAnimation(proto.NewWriter(proto.SkillCastStarted).Bytes())
	if a.wv.facing != next {
		t.Fatalf("next cast start did not turn toward its target: %v", a.wv.facing)
	}
	if !a.wv.skillFacingChanged {
		t.Fatal("confirmed turn was not queued for the next movement update")
	}
}

func TestEarlierComboAcknowledgmentDoesNotRewindLatestAnimation(t *testing.T) {
	a := inputApp()
	a.state.SelfID = 1
	a.wv.self = &scene.Character{Time: .35}
	first := &requestedSkillPresentation{key: sdata.SkillKey{ID: 100, Level: 1}, target: 2, actor: a.wv.self}
	latest := &requestedSkillPresentation{key: sdata.SkillKey{ID: 101, Level: 1}, target: 2, actor: a.wv.self}
	a.wv.requestedSkills = []*requestedSkillPresentation{first, latest}
	a.wv.requestedSkill = latest
	for _, id := range []uint16{100, 101} {
		a.state.LastSkill = proto.SkillResult{Source: 1, Target: 2, ID: id, Level: 1}
		a.confirmedAnimation(proto.NewWriter(proto.SkillUse).Bytes())
		if a.wv.self.Time != .35 {
			t.Fatal("acknowledgment rewound combo animation")
		}
		if id == 100 && a.wv.requestedSkill != latest {
			t.Fatal("older ack discarded latest prediction")
		}
	}
	if a.wv.requestedSkill != nil || len(a.wv.requestedSkills) != 0 {
		t.Fatal("acknowledged predictions leaked")
	}
}

func TestOlderAreaReplyPreservesNewerComboPrediction(t *testing.T) {
	a := inputApp()
	a.state.SelfID = 1
	a.wv.self = &scene.Character{Time: .35}
	latest := &requestedSkillPresentation{key: sdata.SkillKey{ID: 101, Level: 1}, target: 2, actor: a.wv.self}
	a.wv.requestedSkill = latest
	a.state.LastSkill = proto.SkillResult{Source: 1, Target: 2, ID: 100, Level: 1, Result: 4}
	a.confirmedAnimation(proto.NewWriter(proto.SkillUseNoTarget).Bytes())
	if a.wv.requestedSkill != latest || a.wv.self.Time != .35 {
		t.Fatal("late area reply interrupted newer prediction")
	}
}
