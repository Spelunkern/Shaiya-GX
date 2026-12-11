package app

import "github.com/Spelunkern/Shaiya-GX/internal/game"

// itemBusyTint darkens the icon of an item that a window is holding.
var itemBusyTint = [4]float32{.35, .35, .35, 1}

// itemBusy reports a bag item placed in the blacksmith, a trade, a duel wager
// or the personal market. It stays in its cell but cannot be handled.
func (a *App) itemBusy(key [2]uint8) bool {
	if a.state == nil {
		return false
	}
	if b := &a.blacksmith; a.shop.npcID != 0 && b.npcID == a.shop.npcID && a.blacksmithOpen() {
		for i, placed := range b.selected {
			if placed && b.keys[i] == key {
				return true
			}
		}
	}
	offered := func(offers []game.ExchangeOwnOffer) bool {
		for _, o := range offers {
			if o.Source == key && o.Item.Type != 0 {
				return true
			}
		}
		return false
	}
	if a.state.Exchange.Active && offered(a.state.Exchange.Own[:]) {
		return true
	}
	if a.state.Duel.Phase == game.DuelWager && offered(a.state.Duel.Own[:]) {
		return true
	}
	if v := &a.auction; v.modal == "setup" && v.source.Type != 0 && [2]uint8{v.source.Bag, v.source.Slot} == key {
		return true
	}
	if a.state.MyShop.Phase != 0 {
		for _, s := range a.state.MyShop.Slots {
			if s.Used && s.Bag == key[0] && s.Slot == key[1] {
				return true
			}
		}
	}
	return false
}
