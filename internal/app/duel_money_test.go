package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

func TestDuelGoldFieldOpensTheAmountWindow(t *testing.T) {
	const w, h = 1024, 768
	a := inputApp()
	a.duelUI, _ = ui.NewDuelPanel(inputTextures{})
	a.exchangeMoney, _ = ui.NewExchangeMoney(inputTextures{})
	a.state.Duel.Phase = game.DuelWager
	a.worldControls(&platform.Input{}, w, h)
	x, y := a.duelUI.Origin(w, h)
	a.worldControls(&platform.Input{MouseX: x + 100, MouseY: y + 420, Pressed: true, MouseDown: true}, w, h)
	a.worldControls(&platform.Input{MouseX: x + 100, MouseY: y + 420, Clicked: true}, w, h)
	if !a.duel.moneyOpen {
		t.Fatal("gold field did not open")
	}
}
