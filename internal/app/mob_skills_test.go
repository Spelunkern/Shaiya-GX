package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
)

func TestMobSkillAreaShower(t *testing.T) {
	file, ok := mobSkillAreaShower(sdata.Skill{VisualCode: 68, Target: 7})
	if !ok {
		t.Fatal("meteor visual should use the area shower route")
	}
	if file != "Effect/DA_area_meteor.EFT" {
		t.Fatalf("meteor library = %q", file)
	}

	if _, ok := mobSkillAreaShower(sdata.Skill{VisualCode: 68, Target: 1}); ok {
		t.Fatal("meteor visual with a non-area target should not use the shower route")
	}
}
