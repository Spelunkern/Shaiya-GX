package world

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

func starterDefs(t *testing.T, rows ...db.BaseItem) {
	t.Helper()
	old := db.MustDefs()
	t.Cleanup(func() { db.SetDefsForTest(old) })
	db.SetDefsForTest(&db.Defs{
		Items: map[db.ItemKey]*db.ItemDef{
			{Type: 1, TypeID: 1}:   {Type: 1, TypeID: 1, Slot: 2, Server: 3, ReqWis: 10},    // sword, 2 sockets
			{Type: 1, TypeID: 2}:   {Type: 1, TypeID: 2, Slot: 2},                           // sword without recreation
			{Type: 19, TypeID: 1}:  {Type: 19, TypeID: 1},                                   // shield
			{Type: 16, TypeID: 1}:  {Type: 16, TypeID: 1, Slot: 1, Server: 2, ReqWis: 20},   // helmet
			{Type: 42, TypeID: 1}:  {Type: 42, TypeID: 1},                                   // mount
			{Type: 25, TypeID: 1}:  {Type: 25, TypeID: 1},                                   // apple
			{Type: 30, TypeID: 1}:  {Type: 30, TypeID: 1, Slot: 1, ReqLevel: 1},             // weapon lapis
			{Type: 30, TypeID: 2}:  {Type: 30, TypeID: 2, Slot: 1, ReqLevel: 1},             // weapon lapis
			{Type: 30, TypeID: 3}:  {Type: 30, TypeID: 3, Slot: 1, ReqLevel: 1},             // weapon lapis
			{Type: 30, TypeID: 10}: {Type: 30, TypeID: 10, Slot: 1, Classes: [6]bool{true}}, // armour-only lapis
		},
		BaseItems: map[db.BaseItemKey][]db.BaseItem{{Family: 0, Job: 0}: rows},
	})
}

func TestStarterItemsKeepNativePlacementWithoutPositions(t *testing.T) {
	starterDefs(t,
		db.BaseItem{Type: 1, TypeID: 1, Count: 1},
		db.BaseItem{Type: 25, TypeID: 1, Count: 10},
		db.BaseItem{Type: 19, TypeID: 1, Count: 1})
	got := starterItems(0, 0)
	if len(got) != 3 || got[0].Bag != 0 || got[0].Slot != weaponSlot ||
		got[1].Bag != 1 || got[1].Slot != 0 || got[2].Bag != 1 || got[2].Slot != 1 {
		t.Fatalf("native placement changed: %+v", got)
	}
}

func TestStarterItemsAreEquippedInAnySlotTheyFit(t *testing.T) {
	starterDefs(t,
		db.BaseItem{Type: 16, TypeID: 1, Count: 1, Placed: true, Bag: 0, Slot: 0},
		db.BaseItem{Type: 42, TypeID: 1, Count: 1, Placed: true, Bag: 0, Slot: 13},
		db.BaseItem{Type: 1, TypeID: 1, Count: 1, Placed: true, Bag: 0, Slot: 5},
		db.BaseItem{Type: 19, TypeID: 1, Count: 1, Placed: true, Bag: 0, Slot: 6},
		db.BaseItem{Type: 25, TypeID: 1, Count: 5, Placed: true, Bag: 3, Slot: 7})
	want := [][2]uint8{{0, 0}, {0, 13}, {0, 5}, {0, 6}, {3, 7}}
	got := starterItems(0, 0)
	if len(got) != len(want) {
		t.Fatalf("items %+v", got)
	}
	for i, p := range want {
		if got[i].Bag != p[0] || got[i].Slot != p[1] {
			t.Fatalf("item %d at %d/%d, want %v", i, got[i].Bag, got[i].Slot, p)
		}
	}
}

func TestStarterItemsMovedToBagWhenPositionIsInvalidOrTaken(t *testing.T) {
	starterDefs(t,
		db.BaseItem{Type: 1, TypeID: 1, Count: 1, Placed: true, Bag: 0, Slot: 0}, // sword in the helmet slot
		db.BaseItem{Type: 25, TypeID: 1, Count: 5, Placed: true, Bag: 1, Slot: 0},
		db.BaseItem{Type: 25, TypeID: 1, Count: 6, Placed: true, Bag: 1, Slot: 0},  // taken
		db.BaseItem{Type: 16, TypeID: 1, Count: 1, Placed: true, Bag: 0, Slot: 14}) // beyond the equipment slots
	got := starterItems(0, 0)
	if len(got) != 4 {
		t.Fatalf("items %+v", got)
	}
	for i, p := range [][2]uint8{{1, 0}, {1, 1}, {1, 2}, {1, 3}} {
		if got[i].Bag != p[0] || got[i].Slot != p[1] {
			t.Fatalf("item %d at %d/%d, want %v", i, got[i].Bag, got[i].Slot, p)
		}
	}
}

func TestStarterGemsKeepOnlyValidOnes(t *testing.T) {
	starterDefs(t, db.BaseItem{Type: 1, TypeID: 1, Count: 1, Placed: true, Bag: 0, Slot: 5,
		Gems: [6]uint8{1, 10, 1, 2, 99, 3}})
	// 1 fits; 10 is for armour; 1 again repeats; 2 fits the second socket; 99
	// does not exist; 3 has no socket left.
	if g := starterItems(0, 0)[0].Gems; g != [6]uint8{1, 0, 0, 2, 0, 0} {
		t.Fatalf("gems %v", g)
	}
}

func TestStarterCraftNameIsClampedToWhatTheItemAllows(t *testing.T) {
	old := enchantConfig
	t.Cleanup(func() { enchantConfig = old })
	enchantConfig.WeaponCap, enchantConfig.ArmorCap = 15, 10
	starterDefs(t)
	sword := db.MustDefs().Item(1, 1)
	cases := []struct {
		name      string
		itemType  uint8
		def       *db.ItemDef
		craft, ok string
	}{
		{"valid", 1, sword, "05000007000000000012", "05000007000000000012"},
		{"value above ReqWis", 1, sword, "11000007000000000012", "00000007000000000012"},
		{"stat the weapon cannot take", 1, sword, "00000000000010000000", ""},
		{"too many distinct stats", 1, sword, "01020304000000000000", "01020300000000000000"},
		{"weapon enchant above cap", 1, sword, "05000000000000000016", "05000000000000000000"},
		{"armour enchant uses the plain level", 16, db.MustDefs().Item(16, 1), "00000000000000000008", "00000000000000000008"},
		{"armour enchant above its cap", 16, db.MustDefs().Item(16, 1), "00000000000000000011", ""},
		{"armour enchant at its cap", 16, db.MustDefs().Item(16, 1), "00000000000000000010", "00000000000000000010"},
		{"old 50-based armour value is invalid", 16, db.MustDefs().Item(16, 1), "00000000000000000058", ""},
		{"item without recreation", 1, db.MustDefs().Item(1, 2), "05000000000000000005", ""},
		{"malformed", 1, sword, "5", ""},
	}
	for _, c := range cases {
		if got := ValidStarterCraft(c.itemType, c.def, c.craft); got != c.ok {
			t.Errorf("%s: %q -> %q, want %q", c.name, c.craft, got, c.ok)
		}
	}
}

func TestStarterIdentityIgnoredOnStacks(t *testing.T) {
	starterDefs(t, db.BaseItem{Type: 1, TypeID: 1, Count: 3, Placed: true, Bag: 1, Slot: 0,
		Gems: [6]uint8{1}, CraftName: "05000000000000000005"})
	it := starterItems(0, 0)[0]
	if it.Gems != [6]uint8{} || it.CraftName != "" {
		t.Fatalf("stack carries identity: %+v", it)
	}
}
