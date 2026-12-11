package world

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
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

func TestDuelWindowClosingRequests(t *testing.T) {
	for _, op := range []packet.Opcode{0x0204, 0x050A, 0x0703, 0x0801, 0x0902, 0x2301} {
		if !closesDuelWindow(op) {
			t.Errorf("0x%04X keeps the window", uint16(op))
		}
	}
	for _, op := range []packet.Opcode{packet.CharacterMove, 0x2409, 0x240A, 0x240B, 0x240C} {
		if closesDuelWindow(op) {
			t.Errorf("0x%04X closes the window", uint16(op))
		}
	}
}

func TestGMDuelLiftsImmunity(t *testing.T) {
	s := &Session{isAdmin: true, gmImmune: true, player: &ConnectedPlayer{}}
	if !s.invulnerable() {
		t.Fatal("immune GM can be hit")
	}
	s.player.gmDuel.Store(true)
	if s.invulnerable() {
		t.Fatal("GM duel kept the immunity")
	}
}
