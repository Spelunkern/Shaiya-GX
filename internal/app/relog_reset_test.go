package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

func TestRelogClosesNPCWindows(t *testing.T) {
	a := &App{gateConfirm: &ui.Message{Visible: true}}
	a.shop = shopView{npcID: 7, talk: true}
	a.bank.npcID, a.blacksmith.npcID, a.gate.npc, a.house.npc = 7, 7, 7, 7
	a.resetCharacterViews()
	if a.shop.npcID != 0 || a.shop.talk || a.bank.npcID != 0 || a.blacksmith.npcID != 0 || a.gate.npc != 0 || a.house.npc != 0 || a.gateConfirm.Visible {
		t.Fatal("an NPC window survived the relog")
	}
}
