package world

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
)

func TestShopBuyAndSellRequireNearbyMerchant(t *testing.T) {
	s, add := forgeRuleSession(t)
	db.MustDefs().Items[db.ItemKey{Type: 100, TypeID: 250}] = &db.ItemDef{Type: 100, TypeID: 250, Count: 255, Buy: 10, Sell: 3}
	card := add(db.Item{Bag: 1, Slot: 0, Type: 100, TypeID: 250, Count: 5})
	besideMerchant(t, s)
	npcDefs[0][0].ShopItems = [][2]uint8{{100, 250}}
	merchant, x, money := s.usingNpc, s.char.PosX, s.char.Money
	buy := func() {
		w := packet.New(packet.ShopBuy)
		w.U32(merchant)
		w.U8(0)
		w.Count(1)
		s.handleShopBuy(w.MustFinish()[2:])
	}
	sell := func() { s.handleShopSell(proto.ShopSellPacket(card.Bag, card.Slot, 1)) }

	s.char.PosX = x + merchantRange + 3
	buy()
	sell()
	s.char.PosX, s.usingNpc = x, 0
	buy()
	sell()
	if s.char.Money != money || s.items[0].Count != 5 {
		t.Fatalf("traded away from the merchant: money %d, stack %d", s.char.Money, s.items[0].Count)
	}
	s.usingNpc = merchant
	buy()
	if s.char.Money != money-10 || s.items[0].Count != 6 {
		t.Fatalf("nearby purchase refused: money %d, stack %d", s.char.Money, s.items[0].Count)
	}
}
