package scene

import (
	"github.com/Spelunkern/Shaiya-GX/internal/data/model"
	"testing"
)

func TestSkillActionsFollowNativeCommonBranches(t *testing.T) {
	if SkillCastAction(1, 3) != 88 || SkillCastAction(0, 1) != 85 || SkillCastAction(0, 4) != 91 {
		t.Fatal("casting ready action")
	}
	for _, tc := range []struct {
		anim                   uint16
		attack, effect, weapon uint8
		want                   int
	}{
		{100, 1, 3, 7, 100}, {110, 1, 1, 1, 110}, {0, 1, 1, 1, 35},
		{1, 3, 3, 13, 90}, {0, 3, 1, 13, 87}, {0, 0, 4, 1, 93},
	} {
		if got := SkillAction(tc.anim, tc.attack, tc.effect, tc.weapon, 0); got != tc.want {
			t.Errorf("%+v: %d", tc, got)
		}
	}
}

func TestCastCanBeInterruptedWithoutReleasingDeath(t *testing.T) {
	c := &Character{locked: true, castLeft: 2, clip: &Clip{ani: &model.ANI{Start: 0, End: 300}}}
	c.Update(.5)
	if !c.locked || c.castLeft != 1.5 {
		t.Fatal("cast released before its duration")
	}
	c.CancelCast()
	if c.locked || c.castLeft != 0 {
		t.Fatal("movement did not interrupt casting")
	}
	c.locked, c.hold = true, true
	c.CancelCast()
	if !c.locked || !c.hold {
		t.Fatal("cast interruption released death")
	}
}

func TestDeathHoldsLastFrame(t *testing.T) {
	c := &Character{locked: true, hold: true, oneShot: true, clip: &Clip{ani: &model.ANI{Start: 0, End: 30}}}
	c.Update(10)
	if c.Time != 1 || c.clip.frame(c.Time, c.oneShot) != 30 {
		t.Fatal("death looped instead of holding its final frame")
	}
	c.ReleaseAction()
	if c.locked {
		t.Fatal("resurrection did not release death pose")
	}
}

func TestSpinRepeatsThenExpiresAndCanBeReplaced(t *testing.T) {
	c := &Character{locked: true, spinLeft: 2, clip: &Clip{ani: &model.ANI{Start: 0, End: 6}}}
	for range 90 {
		c.Update(1.0 / 60)
		if !c.ActionActive() || c.Time >= .2 {
			t.Fatal("spin stopped instead of looping", c.Time, c.spinLeft)
		}
	}
	c.ReleaseAction()
	if c.ActionActive() || c.spinLeft != 0 {
		t.Fatal("spin resisted replacement")
	}
	c.locked, c.spinLeft = true, 2
	c.Update(2.01)
	if c.ActionActive() {
		t.Fatal("spin did not expire")
	}
}

func TestAirborneActionReplacesJumpClip(t *testing.T) {
	assets := NewAssets(nil)
	jump, swing := poseTestClip(3), poseTestClip(3)
	assets.clips["ani:character/human/ani/humf_008_jump.ani"] = jump
	assets.clips["ani:character/human/ani/humf_020_swing.ani"] = swing
	actions := make([]model.Action, 35)
	actions[8] = model.Action{Name: "humf_008_jump.ANI", Mode: 2}
	actions[20] = model.Action{Name: "humf_020_swing.ANI", Mode: 2}
	c := &Character{assets: assets, folder: "Human", prefix: "humf", weaponType: 45, actionsLoaded: true, actions: actions}
	if !c.PlayAction(8, false) || !c.PlayingAction(8) {
		t.Fatal("jump clip did not start")
	}
	if !c.PlayAction(20, false) || !c.PlayingAction(20) {
		t.Fatal("an airborne action must replace the jump clip")
	}
	if c.PlayingAction(8) {
		t.Fatal("the jump clip stayed locked after the swing")
	}
}

func TestLateSkillResultDoesNotCutTheJumpClip(t *testing.T) {
	jump := &Character{locked: true, actionSlot: 8, clip: &Clip{ani: &model.ANI{Start: 0, End: 24}}}
	jump.ReleaseActionExceptJump()
	if !jump.PlayingAction(8) {
		t.Fatal("a rejected skill released the jump clip")
	}
	pose := &Character{locked: true, actionSlot: 20, clip: &Clip{ani: &model.ANI{Start: 0, End: 24}}}
	pose.ReleaseActionExceptJump()
	if pose.ActionActive() {
		t.Fatal("a skill pose must still be released")
	}
	var none *Character
	none.ReleaseActionExceptJump()
}

// The Wind Spin returns early from Update; the cloak clock must still run or
// the cape hangs frozen for the whole spin.
func TestCloakKeepsSimulatingDuringSpin(t *testing.T) {
	c := &Character{locked: true, spinLeft: 2, clip: &Clip{ani: &model.ANI{Start: 0, End: 6}}, cloak: &cloakInstance{}}
	c.Update(1.0 / 60)
	if c.cloak.elapsed <= 0 {
		t.Fatal("cloak physics clock stopped while spinning")
	}
}

// Game.exe 0x40ff40 maps each weapon kind to its ALT damage action, which sits
// right after that kind's attack actions (ALT "..damage" follows "..attack04").
func TestDamageReactionTableFollowsAttackActions(t *testing.T) {
	for kind, want := range damageActions {
		if kind == 0 {
			continue
		}
		attack := AttackAction(uint8(kind), 0)
		switch kind {
		case 11, 14:
			attack = 56
		case 12:
			attack = 60
		case 13:
			attack = 31
		}
		if want < attack || want > attack+4 {
			t.Fatalf("kind %d damage slot %d is not next to its attack slot %d", kind, want, attack)
		}
	}
}

func TestDamageReactionNeverInterruptsAnAction(t *testing.T) {
	busy := &Character{locked: true, clipName: "000_normal"}
	if busy.PlayDamageReaction(1) {
		t.Fatal("a running action was replaced")
	}
	moving := &Character{clipName: "002_run"}
	if moving.PlayDamageReaction(1) {
		t.Fatal("a running character flinched")
	}
	if (&Character{clipName: "000_normal"}).PlayDamageReaction(0) {
		t.Fatal("an unarmed character used a weapon damage action")
	}
	if (&Character{clipName: "000_normal", Concealed: true}).PlayDamageReaction(1) {
		t.Fatal("a concealed character flinched")
	}
}

// The edge test of Game.exe 0x41b300: a frame fires once, on the update that
// carries the cursor from before it to at-or-after it, including a loop wrap.
func TestCrossedFrameFiresOnceAtTheEdge(t *testing.T) {
	c := &Character{clip: &Clip{ani: &model.ANI{Start: 0, End: 60}}}
	c.eventPrev, c.eventCur = 3.0/30, 5.5/30
	if !c.CrossedFrame(5) {
		t.Fatal("frame 5 was passed but not reported")
	}
	c.eventPrev, c.eventCur = 5.5/30, 8.0/30
	if c.CrossedFrame(5) {
		t.Fatal("frame 5 fired twice")
	}
	c.eventPrev, c.eventCur = 28.0/30, 2.0/30 // looped
	if !c.CrossedFrame(1) || c.CrossedFrame(10) || !c.CrossedFrame(29) {
		t.Fatal("loop wrap misreported")
	}
	if (*Character)(nil).CrossedFrame(1) {
		t.Fatal("nil character crossed a frame")
	}
}

func TestMovementHandsSpinOverToLocomotion(t *testing.T) {
	assets := NewAssets(nil)
	for _, name := range []string{"000_normal", "001_walk", "002_run", "007_swim"} {
		assets.clips["ani:character/human/ani/humf_"+name+".ani"] = poseTestClip(3)
	}
	spinning := func() *Character {
		return &Character{assets: assets, folder: "Human", prefix: "humf", locked: true, spinLeft: 2, clip: poseTestClip(3)}
	}
	c := spinning()
	c.SetClip("000_normal")
	if !c.ActionActive() || c.spinLeft == 0 {
		t.Fatal("standing cut the spin loop")
	}
	for _, name := range []string{"001_walk", "002_run", "007_swim"} {
		c = spinning()
		c.SetClip(name)
		if c.ActionActive() || c.spinLeft != 0 || c.clipName != name {
			t.Fatalf("%s did not take over from the spin", name)
		}
		if c.blendLeft <= 0 {
			t.Fatalf("%s cut the spin without a blend", name)
		}
	}
}

func TestPlayingCombatActionTracksSwingAndSkillClips(t *testing.T) {
	if (*Character)(nil).PlayingCombatAction() {
		t.Fatal("nil character reported playing combat action")
	}
	gesture := &Character{locked: true, clip: poseTestClip(3)}
	if gesture.PlayingCombatAction() {
		t.Fatal("non-combat action reported as combat action")
	}
	skill := &Character{locked: true, actionID: 7, combatActionID: 7, clip: poseTestClip(3)}
	if !skill.PlayingCombatAction() {
		t.Fatal("skill action not reported by PlayingCombatAction")
	}
	c := &Character{
		locked:         true,
		actionID:       3,
		combatActionID: 3,
		clip:           &Clip{ani: &model.ANI{Start: 0, End: 45}},
	}
	if !c.PlayingCombatAction() {
		t.Fatal("basic attack did not report active")
	}
	c.Update(.5)
	if !c.PlayingCombatAction() {
		t.Fatal("basic attack cleared before clip ended")
	}
	c.Update(1.1)
	if c.PlayingCombatAction() {
		t.Fatal("basic attack remained active after clip finished")
	}
}
