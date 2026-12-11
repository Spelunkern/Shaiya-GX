package world

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

func TestBoundItemsStayWithTheirOwner(t *testing.T) {
	s, add := forgeRuleSession(t)
	for og := range uint8(3) {
		key := db.ItemKey{Type: 100, TypeID: 240 + og}
		db.MustDefs().Items[key] = &db.ItemDef{Type: key.Type, TypeID: key.TypeID, Count: 1, ReqOg: og}
		add(db.Item{Bag: 1, Slot: og, Type: key.Type, TypeID: key.TypeID, Count: 1})
	}
	// The account warehouse takes free and account-bound items only.
	plan := &warehousePlan{char: s.char, items: append([]db.Item(nil), s.items...)}
	for slot := range uint8(3) {
		plan.warehouseDeposit(1, slot, slot)
	}
	if len(plan.stored) != 2 || len(plan.items) != 1 || plan.items[0].TypeID != 242 {
		t.Fatalf("warehouse stored %+v kept %+v", plan.stored, plan.items)
	}
	for _, slot := range []uint8{1, 2} {
		s.handleDropItem([]byte{0, 0, 1, slot, 1, 0})
	}
	if len(s.items) != 3 {
		t.Fatalf("a bound item was dropped: %+v", s.items)
	}
}
