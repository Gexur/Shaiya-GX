package world

import (
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

func TestBattlefieldRuneMallUseAndPvPCredit(t *testing.T) {
	account := testAccount(t)
	id, err := db.CreateCharacter(account, db.NewCharacter{
		Name: "BattleRuneTester", MapID: 1, HP: 100, MP: 100, SP: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	ch, err := db.CharacterDetail(uint32(account.UserUID), id)
	if err != nil {
		t.Fatal(err)
	}
	s, wire := gmWireSession(t, ch, false)
	s.accountID = uint32(account.UserUID)
	initialKills := ch.Kills
	s.player = RegisterPlayer(ch, nil, false, FactionLight, s.out, s.logger, s)
	t.Cleanup(s.player.Unregister)

	s.handlePointBuy(proto.MallBuyPacket("GX_BattlefieldRune"))
	purchase, err := proto.DecodeMallPurchase(waitWorldPacket(t, wire, proto.PointBuy))
	if err != nil || purchase.Result != pointBuyOK || purchase.Cost != 0 || len(s.items) != 1 {
		t.Fatalf("rune purchase: %+v, items=%v, error=%v", purchase, s.items, err)
	}
	def := db.MustDefs().EffectSkill(327, 1)
	if def == nil || def.AbilityType[0] != 47 || def.AbilityValue[0] != 1 || !def.KeepOnDeath {
		t.Fatalf("rune definition: %+v", def)
	}
	runeItem := s.items[0]
	if runeItem.Type != 100 || runeItem.TypeID != 255 || runeItem.Count != 1 {
		t.Fatalf("unexpected rune item: %+v", runeItem)
	}
	s.player.QueuePvPKill()
	s.handleUseItem(proto.UseItemPacket(runeItem.Bag, runeItem.Slot))
	if len(s.items) != 0 || len(s.buffs) != 1 || s.buffs[0].SkillID != 327 ||
		time.Until(s.buffs[0].EndsAt) < 59*time.Minute {
		t.Fatalf("rune use: items=%v, buffs=%v", s.items, s.buffs)
	}
	s.tickPvP()
	if s.char.Kills != initialKills+1 {
		t.Fatalf("activation modified an earlier kill: %d", s.char.Kills)
	}

	s.clearBuffsOnDeath()
	if len(s.buffs) != 1 || s.buffs[0].SkillID != 327 {
		t.Fatalf("rune lost on death: %+v", s.buffs)
	}
	s.player.QueuePvPKill()
	s.tickPvP()
	if s.char.Kills != initialKills+3 {
		t.Fatalf("kill count with +1 rune: %d, want %d", s.char.Kills, initialKills+3)
	}

	stronger := *def
	stronger.AbilityValue[0] = 4
	buff, ok := s.addEffect(&stronger, 0, id)
	if !ok || len(s.buffs) != 1 {
		t.Fatalf("rune reactivation: %+v", s.buffs)
	}
	s.player.QueuePvPKill()
	s.processBuffsAt(buff.EndsAt)
	s.player.QueuePvPKill()
	s.tickPvP()
	if s.char.Kills != initialKills+9 {
		t.Fatalf("kill count after +4 then expiry: %d, want %d", s.char.Kills, initialKills+9)
	}
}
