package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
)

func TestRefuseBoundByRestrictionLevel(t *testing.T) {
	a := inputApp()
	a.items = map[sdata.ItemKey]*sdata.Item{}
	for og := range uint8(3) {
		a.items[sdata.ItemKey{Type: 25, TypeID: og + 1}] = &sdata.Item{ReqOG: og}
	}
	for og := range uint8(3) {
		it := proto.InventoryItem{Type: 25, TypeID: og + 1}
		// Level 1 guards trade, duel, market, auction and guild bank; level 2
		// the account warehouse.
		if a.refuseBound(it, 1) != (og >= 1) || a.refuseBound(it, 2) != (og >= 2) {
			t.Fatalf("restriction %d judged wrongly", og)
		}
	}
}
