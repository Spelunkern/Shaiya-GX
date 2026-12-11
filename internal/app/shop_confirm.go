package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// saleConfirmText is the confirmation the original asks before selling a
// single item (Game.exe 0x5082d0): types 100-103 (cash items) use SysMsg 817 (0x331),
// types 27-29 and 99 (quest items) use 10088 (0x2768), and any other item whose name grade
// (runtime byte 0x18) is 2 or more uses 860 (0x35c). Plain items sell at once.
// Stacks go through the quantity window and are never confirmed.
func (a *App) saleConfirmText(it proto.InventoryItem) (int, bool) {
	switch it.Type {
	case 100, 101, 102, 103:
		return 817, true
	case 27, 28, 29, 99:
		return 10088, true
	}
	if d := a.itemsItem(it.Type, it.TypeID); d != nil && d.NameGrade() >= 2 {
		return 860, true
	}
	return 0, false
}

// sellSingle sells one item, asking first when the original would.
func (a *App) sellSingle(source [2]uint8) {
	it, ok := a.state.Inventory[source]
	if !ok {
		return
	}
	id, ask := a.saleConfirmText(it)
	if !ask || a.sellConfirm == nil {
		a.sellItem(source, 1)
		return
	}
	a.sellPending = saleConfirm{npcID: a.shop.npcID, source: source, item: it}
	a.sellConfirm.Open(a.tr(id), true)
}

// updateSaleConfirm runs the open confirmation and reports that it has the input.
func (a *App) updateSaleConfirm(in *platform.Input, w, h int) bool {
	if a.sellConfirm == nil || !a.sellConfirm.Visible {
		return false
	}
	q := a.sellPending
	e := a.state.Entities[q.npcID]
	// Never apply a stale answer to another merchant or a replaced bag item.
	if e == nil || e.NpcType != 1 || a.state.Self.Dead || a.shop.npcID != q.npcID || a.shop.pending ||
		a.inventory.pending || a.state.Inventory[q.source] != q.item {
		a.sellConfirm.Visible = false
		return false
	}
	switch a.sellConfirm.Update(in, w, h) {
	case ui.MessageOK:
		a.sellConfirm.Visible = false
		a.sellItem(q.source, 1)
	case ui.MessageNone:
	default:
		a.sellConfirm.Visible = false
	}
	return true
}

type saleConfirm struct {
	npcID  uint32
	source [2]uint8
	item   proto.InventoryItem
}
