package app

import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// drawFactionStage renders the country screen's backdrop, banners and pick
// effects through the native orthographic camera (see scene.FactionStage).
func (a *App) drawFactionStage(w, h int) {
	if a.screen != screenCharacters || a.state == nil || a.state.Phase != game.PhaseFaction || a.factionUI == nil {
		a.factionUI.SetStaged(false)
		return
	}
	if a.factionStage == nil {
		a.factionStage = scene.LoadFactionStage(a.assets)
	}
	// The interface may be scaled down; the stage must use the same logical size.
	if scale := a.uiScale(w, h); scale != 1 {
		w, h = int(math.Round(float64(w)/scale)), int(math.Round(float64(h)/scale))
	}
	a.factionUI.Staged = true
	var layers []scene.FactionLayer
	for _, l := range a.factionUI.Backdrop(w, h) {
		layers = append(layers, scene.FactionLayer{Tex: l.Tex, X: l.X, Y: l.Y, W: l.W, H: l.H, Panel: l.Panel})
	}
	a.factionStage.Update(a.frameDT)
	a.factionStage.Draw(a.scene3d, w, h, layers)
}
