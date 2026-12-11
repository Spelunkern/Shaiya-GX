package world

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

// The Craftname enchant pair is the plain level for weapons and armor alike;
// the item's kind picks the rate table and the bonus.
func TestEnchantLevelIsPlainForArmorAndWeapons(t *testing.T) {
	old := enchantConfig
	t.Cleanup(func() { enchantConfig = old })
	enchantConfig.WeaponCap, enchantConfig.ArmorCap = 20, 20
	enchantConfig.WeaponRate[5], enchantConfig.DefenseRate[5] = 111, 222
	if rate, ok := enchantRate(db.Item{Type: 1, CraftName: "00000000000000000005"}, nil); !ok || rate != 111 {
		t.Fatalf("weapon +5 uses rate %d (%v)", rate, ok)
	}
	if rate, ok := enchantRate(db.Item{Type: 17, CraftName: "00000000000000000005"}, nil); !ok || rate != 222 {
		t.Fatalf("armor +5 uses rate %d (%v)", rate, ok)
	}
	if _, ok := enchantRate(db.Item{Type: 17, CraftName: "00000000000000000020"}, nil); ok {
		t.Fatal("armor at its cap can still be enchanted")
	}
	if !isEnchantWeapon(1) || !isEnchantWeapon(45) || isEnchantWeapon(17) || isEnchantWeapon(22) {
		t.Fatal("weapon and armor kinds mixed up")
	}
}
