package app

import (
	"fmt"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
)

// itemSoundTable is Game.exe 0x4c9140: the ui_armorNNN cue of every item type
// (1..97). GX plays it on every confirmed item move.
var itemSoundTable = [98]uint8{0, 14, 15, 12, 13, 6, 8, 10, 11, 16, 16, 8, 7, 17, 18, 9, 2, 0, 1, 5, 3, 4, 19, 20, 22, 23, 24, 23, 23, 23, 23, 2, 0, 1, 5, 3, 4, 19, 23, 22, 21, 23, 23, 23, 23, 14, 15, 12, 13, 6, 6, 8, 8, 10, 10, 11, 11, 16, 16, 8, 7, 7, 17, 17, 18, 9, 2, 0, 1, 5, 3, 4, 2, 0, 1, 5, 3, 4, 23, 23, 23, 2, 0, 1, 5, 3, 4, 2, 0, 1, 5, 3, 4, 23, 19, 23, 20, 21}

func itemSoundName(itemType uint8) string {
	if itemType == 0 {
		return ""
	}
	// The switch's default case, ui_armor023, covers every type past 97.
	if int(itemType) >= len(itemSoundTable) {
		return "ui_armor023.ogg"
	}
	return fmt.Sprintf("ui_armor%03d.ogg", itemSoundTable[itemType])
}

// storedItem is what the client holds at a slot of a bag, the warehouse or the
// guild bank before a packet is applied.
func (a *App) storedItem(it proto.InventoryItem) proto.InventoryItem {
	switch it.Bag {
	case proto.WarehouseBag:
		return a.state.Warehouse[it.Slot]
	case proto.GuildBankBag:
		return a.state.Guild.Bank[it.Slot]
	}
	return a.state.Inventory[[2]uint8{it.Bag, it.Slot}]
}

// itemMoveSoundType is Game.exe 0x56ad80, the confirmed-move handler: every move
// plays the cue of the item now in the second slot, or of the first when that
// slot is empty. Equipment, bags and the warehouse all use it. World also echoes
// both slots unchanged when it refuses a move; that stays silent.
func (a *App) itemMoveSoundType(p []byte) uint8 {
	moved, err := proto.DecodeItemMove(p)
	if err != nil || moved[0].Bag == moved[1].Bag && moved[0].Slot == moved[1].Slot {
		return 0
	}
	unchanged := func(after proto.InventoryItem) bool {
		before := a.storedItem(after)
		if after.Type == 0 || after.Count == 0 {
			return before.Type == 0 || before.Count == 0
		}
		return after == before
	}
	if unchanged(moved[0]) && unchanged(moved[1]) {
		return 0
	}
	for _, after := range [2]proto.InventoryItem{moved[1], moved[0]} {
		if after.Type != 0 && after.Count != 0 {
			return after.Type
		}
	}
	return 0
}

// playItemSound is a global interface cue (native position 0x22094c8, no
// distance falloff).
func (a *App) playItemSound(itemType uint8) {
	if a.sound == nil {
		return
	}
	if name := itemSoundName(itemType); name != "" {
		file := a.audioPath(name, false)
		a.audioError(file, a.sound.Play(file, .6))
	}
}

// groundDropSound is Game.exe 0x428470: a dropped item announces itself with a
// cue chosen by its type. Money has its own; types 22-25, 27-30, 37-41, 44,
// 78-80, 96-97 and 99-103 use ui_itemdrop2 and the rest ui_itemdrop1.
func groundDropSound(itemType uint8) string {
	switch itemType {
	case 26:
		return "ui_moneydrop1.ogg"
	case 22, 23, 24, 25, 27, 28, 29, 30, 37, 38, 39, 40, 41, 44, 78, 79, 80, 96, 97, 99, 100, 101, 102, 103:
		return "ui_itemdrop2.ogg"
	}
	return "ui_itemdrop1.ogg"
}
