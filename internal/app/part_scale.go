package app

import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

func (a *App) partGroupScale(part int) float64 {
	other := ui.EffectiveUIScale(a.physW, a.physH, a.appliedScale(ui.UIScaleOther))
	if other == 0 {
		return 1
	}
	return ui.EffectiveUIScale(a.physW, a.physH, a.appliedScale(part)) / other
}

// The revolver and the Z/X potions use the skill-bar scale, each around its own bottom edge.
const (
	skillPotionBar   = -1
	skillRevolverBar = -2
	charTargetFrame  = 1
)

func (a *App) partAnchor(part, bar, w, h int) (int, int) {
	switch part {
	case ui.UIScaleChat:
		return 0, h
	case ui.UIScaleSkills:
		if bar == skillPotionBar {
			x, y := ui.QuickPotionOrigin(a.quickPotions.Position, w, h)
			return x, y + ui.QuickPotionHeight
		}
		if bar == skillRevolverBar {
			box := a.revolverBounds(w, h)
			return box.X, box.Y + box.H
		}
		if a.actionBar == nil {
			return 0, h
		}
		x, y := a.actionBar.Origin(bar, w, h)
		_, height := a.actionBar.Size(bar)
		return x, y + height
	case ui.UIScaleChar:
		if bar == charTargetFrame {
			if a.hud == nil {
				return 256, 0
			}
			return a.hud.TargetOrigin(w, h)
		}
		if a.hud == nil {
			return 8, 8
		}
		return a.hud.Origin(w, h)
	case ui.UIScaleMap:
		if a.minimap == nil {
			return w, 14
		}
		x, y := a.minimap.Origin(w, h)
		return x + ui.MinimapWidth, y
	case ui.UIScaleBottom:
		return w / 2, h
	default:
		return 0, 0
	}
}

func (a *App) bottomScreenHeight(w, h int) int {
	return int(math.Round(float64(ui.BottomBarHeight(w, h)) * a.partGroupScale(ui.UIScaleBottom)))
}

func (a *App) localPartPointer(part, bar, x, y, w, h int) (int, int) {
	k := a.partGroupScale(part)
	if k == 1 {
		return x, y
	}
	ax, ay := a.partAnchor(part, bar, w, h)
	return ax + int(math.Round(float64(x-ax)/k)), ay + int(math.Round(float64(y-ay)/k))
}

func (a *App) partGlobalPointer(part, bar, x, y, w, h int) (int, int) {
	k := a.partGroupScale(part)
	if k == 1 {
		return x, y
	}
	ax, ay := a.partAnchor(part, bar, w, h)
	return ax + int(math.Round(float64(x-ax)*k)), ay + int(math.Round(float64(y-ay)*k))
}

func (a *App) withPartPointer(part, bar int, in *platform.Input, w, h int) platform.Input {
	out := *in
	out.MouseX, out.MouseY = a.localPartPointer(part, bar, in.MouseX, in.MouseY, w, h)
	return out
}

func (a *App) withPartScale(part, bar, w, h int, draw func()) {
	k := a.partGroupScale(part)
	if k == 1 || a.sprites == nil {
		draw()
		return
	}
	ax, ay := a.partAnchor(part, bar, w, h)
	mx, my := a.lastMouseX, a.lastMouseY
	a.lastMouseX, a.lastMouseY = a.localPartPointer(part, bar, mx, my, w, h)
	a.sprites.Flush()
	render.SetUIGroupScale(float64(ax), float64(ay), k)
	draw()
	a.sprites.Flush()
	render.SetUIGroupScale(0, 0, 1)
	a.lastMouseX, a.lastMouseY = mx, my
}

func (a *App) skillsInput(in *platform.Input, w, h int) platform.Input {
	if a.actionBar == nil || a.partGroupScale(ui.UIScaleSkills) == 1 {
		return *in
	}
	if bar := a.actionBar.DragBar(); bar >= 0 {
		return a.withPartPointer(ui.UIScaleSkills, bar, in, w, h)
	}
	for bar := range ui.ActionBars {
		if !a.actionBar.Visible(bar) {
			continue
		}
		local := a.withPartPointer(ui.UIScaleSkills, bar, in, w, h)
		x, y := a.actionBar.Origin(bar, w, h)
		bw, bh := a.actionBar.Size(bar)
		if local.MouseX >= x && local.MouseX < x+bw && local.MouseY >= y && local.MouseY < y+bh {
			return local
		}
	}
	out := *in
	out.MouseX, out.MouseY = -1<<20, -1<<20
	return out
}

func (a *App) slotAt(mx, my, w, h int) int {
	if a.actionBar == nil {
		return -1
	}
	in := a.skillsInput(&platform.Input{MouseX: mx, MouseY: my}, w, h)
	return a.actionBar.SlotAt(in.MouseX, in.MouseY, w, h)
}

func (a *App) dragScalePart() (part, bar int, ok bool) {
	if a.hud != nil && a.windowDrag.position == &a.hud.TargetPosition {
		return ui.UIScaleChar, charTargetFrame, true
	}
	if a.hud != nil && a.windowDrag.position == &a.hud.Position {
		return ui.UIScaleChar, 0, true
	}
	if a.minimap != nil && a.windowDrag.position == &a.minimap.Position {
		return ui.UIScaleMap, 0, true
	}
	if a.actionBar != nil {
		for bar := range ui.ActionBars {
			if a.windowDrag.position == &a.actionBar.Position[bar] {
				return ui.UIScaleSkills, bar, true
			}
		}
	}
	if a.windowDrag.position == &a.quickPotions.Position {
		return ui.UIScaleSkills, skillPotionBar, true
	}
	return 0, 0, false
}

func scalePartForLayer(id int) (part, bar int, ok bool) {
	switch id {
	case layerHUD:
		return ui.UIScaleChar, 0, true
	case layerTarget:
		return ui.UIScaleChar, charTargetFrame, true
	case layerMinimap:
		return ui.UIScaleMap, 0, true
	case layerBar0, layerBar1, layerBar2:
		return ui.UIScaleSkills, id - layerBar0, true
	case layerQuickPotions:
		return ui.UIScaleSkills, skillPotionBar, true
	case layerRevolver:
		return ui.UIScaleSkills, skillRevolverBar, true
	default:
		return 0, 0, false
	}
}
