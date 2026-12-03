package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
)

func TestEnchantUsesTheNativeUpgradeMessages(t *testing.T) {
	a := inputApp()
	key := [2]uint8{1, 2}
	a.state.Inventory = map[[2]uint8]proto.InventoryItem{key: {Type: 1, TypeID: 1, Count: 1, Craft: "00000000000000000007"}}
	for _, tc := range []struct {
		craft   string
		success bool
		id      int
		text    string
	}{
		{"00000000000000000007", true, 67, "Sword [7]level Upgrade Completed."},
		{"00000000000000000007", false, 68, "Sword [8]level Upgrade failed."},
		{"00000000000000000052", true, 67, "Sword [2]level Upgrade Completed."},
	} {
		it := a.state.Inventory[key]
		it.Craft = tc.craft
		a.state.Inventory[key] = it
		a.enchant = enchantView{item: key, name: "Sword", success: tc.success}
		a.announceEnchant()
		last := a.state.Chat[len(a.state.Chat)-1]
		if last.MessageID != tc.id || last.Text != tc.text {
			t.Fatalf("got %d %q, want %d %q", last.MessageID, last.Text, tc.id, tc.text)
		}
	}
}
