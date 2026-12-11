package world

import (
	"log"

	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

// starterItems is what a new character of this family and job receives from
// BaseItemsDefs. Rows with a Bag and Slot are placed exactly there, equipped
// (bag 0, any equipment slot the item fits) or carried (bags 1-5); the grant
// does not check level, race or class, and tradability is the item's own.
// A row whose position is invalid or taken goes to the first free carried slot.
// Rows without a position follow CGameData::LoadBaseItem (0x004bf800): the
// first item of type 1..19 is the weapon (slot 5) and the rest fill bag 1.
func starterItems(family, job uint8) []db.Item {
	defs := db.MustDefs()
	rows := defs.BaseItems[db.BaseItemKey{Family: family, Job: job}]
	var out []db.Item
	place := func(row db.BaseItem, def *db.ItemDef, bag, slot uint8) {
		it := db.Item{Type: row.Type, TypeID: row.TypeID, Quality: def.Quality, Count: max(row.Count, 1), Bag: bag, Slot: slot}
		starterIdentity(&it, def, row)
		out = append(out, it)
	}
	carry := func(row db.BaseItem, def *db.ItemDef) {
		free := freeInventorySlots(out)
		if len(free) == 0 {
			log.Printf("GX Server World starter item %d/%d dropped: inventory full", row.Type, row.TypeID)
			return
		}
		place(row, def, free[0][0], free[0][1])
	}
	known := func(row db.BaseItem) *db.ItemDef {
		if row.Type == 0 {
			return nil
		}
		return defs.Item(row.Type, row.TypeID)
	}
	// Rows that fit their position are placed first, so a misplaced row never
	// takes the slot another row asked for.
	var misplaced []db.BaseItem
	for _, row := range rows {
		if !row.Placed {
			continue
		}
		def := known(row)
		if def == nil {
			continue
		}
		switch {
		case findItem(out, row.Bag, row.Slot) >= 0:
			log.Printf("GX Server World starter item %d/%d: slot %d/%d is taken, carried instead", row.Type, row.TypeID, row.Bag, row.Slot)
			misplaced = append(misplaced, row)
		case row.Bag == 0 && slotFailure(def, row.Slot, out) != "":
			log.Printf("GX Server World starter item %d/%d does not fit equipment slot %d, carried instead", row.Type, row.TypeID, row.Slot)
			misplaced = append(misplaced, row)
		default:
			place(row, def, row.Bag, row.Slot)
		}
	}
	for _, row := range misplaced {
		carry(row, known(row))
	}
	for _, row := range rows {
		if row.Placed {
			continue
		}
		def := known(row)
		if def == nil {
			continue
		}
		if row.Type <= 19 && findItem(out, 0, weaponSlot) < 0 {
			place(row, def, 0, weaponSlot)
			continue
		}
		carry(row, def)
	}
	return out
}

// starterIdentity applies the stored gems and Craftname to a granted item,
// keeping only what is valid for it; an invalid part is left at 0 (inactive).
func starterIdentity(it *db.Item, def *db.ItemDef, row db.BaseItem) {
	if it.Count != 1 {
		return
	}
	for i, id := range row.Gems {
		if id == 0 {
			continue
		}
		gem := db.MustDefs().Item(gemItemType, id)
		if gem != nil && lapisiaFits(gem, realType(it.Type)) && gemFits(it, def, gem) {
			it.Gems[i] = id
		}
	}
	it.CraftName = ValidStarterCraft(it.Type, def, row.CraftName)
}

// ValidStarterCraft returns the Craftname the item can actually carry: each
// recreation value up to the item's maximum (ReqWis), only on the stats its
// kind allows, no more distinct stats than Server permits, and an enchant
// within the configured cap (armour is stored as 50+level). Anything else is
// zeroed; an item that takes no recreation at all gets none.
func ValidStarterCraft(itemType uint8, def *db.ItemDef, craft string) string {
	c, ok := ParseCraftName(craft)
	if !ok || def == nil || def.Server == 0 || def.ReqWis <= 0 || def.ReqWis >= 100 {
		return ""
	}
	pairs := craftPairs(c)
	pool := 9
	if rollsStatsOnly(itemType) {
		pool = 6
	}
	distinct := 0
	for stat := range 9 {
		switch {
		case stat >= pool || pairs[stat] > uint32(def.ReqWis):
			pairs[stat] = 0
		case pairs[stat] > 0:
			if distinct++; distinct > int(def.Server) {
				pairs[stat] = 0
			}
		}
	}
	level, weapon := pairs[9], false
	if rt := realType(itemType); rt >= 1 && rt <= 15 {
		weapon = true
	}
	switch {
	case weapon && level > uint32(enchantConfig.WeaponCap):
		pairs[9] = 0
	case !weapon && level != 0 && (level <= 50 || level > 50+uint32(enchantConfig.ArmorCap)):
		pairs[9] = 0
	}
	if pairs == [10]uint32{} {
		return ""
	}
	return craftString(pairs)
}
