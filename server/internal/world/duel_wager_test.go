package world

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

func TestWagerHoldsOnlyTheShownItem(t *testing.T) {
	shown := db.Item{UID: 7, Bag: 1, Slot: 2, Type: 1, TypeID: 1, Count: 5}
	pick := &duelPick{Bag: 1, Slot: 2, Count: 3, Item: shown}
	if !wagerHolds([]db.Item{shown}, pick) {
		t.Fatal("unchanged item left the wager")
	}
	swapped, spent, linked, moved := shown, shown, shown, shown
	swapped.UID, spent.Count, linked.Gems[0], moved.Slot = 8, 2, 1, 3
	for name, it := range map[string]db.Item{"swapped": swapped, "spent": spent, "linked": linked, "moved": moved} {
		if wagerHolds([]db.Item{it}, pick) {
			t.Error(name, "item stayed in the wager")
		}
	}
}
