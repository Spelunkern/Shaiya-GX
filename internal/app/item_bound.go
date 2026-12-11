package app

import "github.com/Spelunkern/Shaiya-GX/internal/proto"

// refuseBound reports an item whose ReqOG is at least level and shows the
// native "Not a tradeable item" (SysMsg 443, Game.exe 0x4b6cd3).
func (a *App) refuseBound(it proto.InventoryItem, level uint8) bool {
	if a.items == nil && a.arc == nil {
		return false // no catalog; World still enforces the restriction
	}
	d := a.itemsItem(it.Type, it.TypeID)
	if d == nil || d.ReqOG < level {
		return false
	}
	a.systemMessage(17, 443, nil)
	return true
}
