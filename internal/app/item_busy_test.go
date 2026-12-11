package app

import "testing"

func TestOfferedItemIsBusyUntilTheTradeEnds(t *testing.T) {
	a := inputApp()
	key := [2]uint8{1, 3}
	a.state.Exchange.Active = true
	a.state.Exchange.Own[2].Source, a.state.Exchange.Own[2].Item.Type = key, 25
	if !a.itemBusy(key) || a.itemBusy([2]uint8{1, 4}) {
		t.Fatal("only the offered cell is busy")
	}
	a.state.Exchange.Active = false
	if a.itemBusy(key) {
		t.Fatal("still busy after the trade")
	}
}
