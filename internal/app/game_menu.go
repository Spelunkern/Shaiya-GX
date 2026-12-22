package app

import (
	"encoding/json"
	"errors"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// syncUserMenuHold keeps the User Option window at its current scale while a
// UI Scale slider is held, so the slider stays under the pointer. Letting go
// applies the new Windows & Menus scale.
func (a *App) syncUserMenuHold() {
	if a.menuOpen && a.gameMenu != nil && a.gameMenu.Page == ui.MenuUser {
		if a.gameMenu.DraggingUIScale() {
			if a.userMenuScaleHold == 0 {
				a.userMenuScaleHold = a.appliedScale(ui.UIScaleOther)
			}
			return
		}
		a.userMenuScaleHold = a.appliedScale(ui.UIScaleOther)
		return
	}
	a.userMenuScaleHold = 0
}

func (a *App) userMenuScale() float64 {
	a.syncUserMenuHold()
	if a.userMenuScaleHold == 0 {
		return a.uiScale(a.physW, a.physH)
	}
	return ui.EffectiveUIScale(a.physW, a.physH, a.userMenuScaleHold)
}

func (a *App) userMenuView() (int, int) {
	scale := a.userMenuScale()
	if scale == 1 || scale <= 0 || a.physW <= 0 {
		return a.physW, a.physH
	}
	return int(math.Round(float64(a.physW) / scale)), int(math.Round(float64(a.physH) / scale))
}

// menuPointer maps a live virtual pointer into the User Option window's scale.
func (a *App) menuPointer(x, y int) (int, int) {
	live, held := a.uiScale(a.physW, a.physH), a.userMenuScale()
	if live == held || held == 0 {
		return x, y
	}
	return int(float64(x) * live / held), int(float64(y) * live / held)
}

func (a *App) userMenuInput(in *platform.Input, w, h int) (platform.Input, int, int) {
	out := *in
	if a.gameMenu == nil || a.gameMenu.Page != ui.MenuUser {
		return out, w, h
	}
	out.MouseX, out.MouseY = a.menuPointer(in.MouseX, in.MouseY)
	w, h = a.userMenuView()
	return out, w, h
}

func (a *App) drawGameMenu(w, h int) {
	live, held := a.uiScale(a.physW, a.physH), a.userMenuScale()
	if a.gameMenu.Page != ui.MenuUser || live == held || live == 0 {
		a.gameMenu.Draw(a.sprites, a.font, w, h, a.white)
		return
	}
	hw, hh := a.userMenuView()
	a.sprites.Flush()
	render.SetUIGroupScale(0, 0, held/live)
	a.gameMenu.Draw(a.sprites, a.font, hw, hh, a.white)
	a.sprites.Flush()
	render.SetUIGroupScale(0, 0, 1)
}

func hasChar(in *platform.Input, want rune) bool {
	return strings.ContainsRune(strings.ToLower(string(in.Chars)), want)
}

func (a *App) openGameMenu() {
	if a.gameMenu == nil {
		return
	}
	a.menuOpen = true
	if a.wv != nil {
		a.wv.menuRight = false
	}
	if a.menuConfirm != nil {
		a.menuConfirm.Visible = false
	}
	a.menuIntent = ui.MenuNone
	a.gameMenu.CharSelect = a.screen != screenWorld
	a.gameMenu.Open(ui.MenuMain)
	a.tooltip = nil
	a.raisePersonal(personalOptions)
}

// toggleCharacterOptions is the Options button of the character window: it
// opens the options window and, pressed again while it is open, closes it.
func (a *App) toggleCharacterOptions(in *platform.Input) {
	if a.menuOpen {
		a.closeGameMenu(in)
		return
	}
	a.openGameMenu()
}

func (a *App) closeGameMenu(in *platform.Input) {
	in.NotifyWindowClosed()
	a.gameMenu.DiscardPage()
	a.applyClientSettings()
	a.menuOpen = false
}

func (a *App) menuBlocksPointer(x, y, w, h int) bool {
	if !a.menuOpen || a.gameMenu == nil {
		return false
	}
	if a.menuPending || a.menuConfirm != nil && a.menuConfirm.Visible ||
		a.gameMenu.DisplayPopupOpen() || a.gameMenu.BindingCapture() {
		return true
	}
	mx, my := a.menuPointer(x, y)
	mw, mh := w, h
	if a.gameMenu.Page == ui.MenuUser {
		mw, mh = a.userMenuView()
	}
	left, top := a.gameMenu.Origin(mw, mh)
	width, height := a.gameMenu.Size()
	return mx >= left && mx < left+width && my >= top && my < top+height && a.optionsInFront(x, y, w, h)
}

// optionsInFront reports whether no other stacked window is in front of the
// options window at the point.
func (a *App) optionsInFront(x, y, w, h int) bool {
	top := a.topPersonalAt(x, y, w, h)
	return top < 0 || top == personalOptions
}

// Options is an ordinary window. It owns pointer gestures started inside it,
// while held movement, automatic travel and gameplay outside keep running.
func (a *App) gameMenuControls(in *platform.Input, w, h int) (platform.Input, bool) {
	controls := *in
	menuIn, mw, mh := a.userMenuInput(in, w, h)
	bindingCapture := a.gameMenu.BindingCapture()
	keyboardCapture := a.gameMenu.DisplayPopupOpen() || bindingCapture
	modal := a.menuPending || a.menuConfirm != nil && a.menuConfirm.Visible
	width, height := a.gameMenu.Size()
	x, y := a.gameMenu.Origin(mw, mh)
	over := pointInside(&menuIn, x, y, width, height) && a.optionsInFront(in.MouseX, in.MouseY, w, h)
	v := a.wv
	if in.Pressed && over {
		v.uiLeft = -3
		a.focusPersonal(personalOptions)
	}
	// As over the other windows, a right press on the options window is its
	// own, but holding it orbits the camera from the next frame on. Open
	// drop-down lists and key capture keep the whole press.
	if in.RightPressed || !in.RightDown {
		v.menuRight = in.RightPressed && in.RightDown && over && keyboardCapture
		if in.RightPressed && in.RightDown && over && !keyboardCapture {
			v.uiRight, v.uiRightWindow = true, true
		}
	}
	// Without a scrollbar under the pointer the wheel zooms the camera
	// (0x4397d0); only the open resolution list scrolls.
	wheelZoom := !keyboardCapture
	owned := v.uiLeft == -3 || v.menuRight || a.windowDrag.position == &a.gameMenu.Position
	cameraDrag := in.RightDown && !in.RightPressed && (v.mouselook || v.uiRight && v.uiRightWindow)
	captured := owned || over && !cameraDrag && (in.Pressed || in.Clicked || in.MouseDown || in.RightPressed || in.RightDown || in.Wheel != 0 && !wheelZoom)
	menuInput := menuIn
	if !captured && !modal {
		menuInput.Pressed, menuInput.Clicked, menuInput.MouseDown = false, false, false
		menuInput.RightPressed, menuInput.RightDown = false, false
		menuInput.Wheel = 0
	}
	a.updateGameMenu(&menuInput, mw, mh)
	if modal || a.menuPending || a.menuConfirm != nil && a.menuConfirm.Visible {
		return platform.Input{MouseX: in.MouseX, MouseY: in.MouseY, SuppressAutoRun: true}, true
	}
	if keyboardCapture || in.HasKey(platform.KeyEscape) || hasChar(in, 'o') {
		controls.Keys = nil
		controls.Chars = nil
		if bindingCapture {
			controls = chatWorldInput(controls)
		} else if keyboardCapture {
			controls.Space = false
			controls.Down = strings.Map(func(r rune) rune {
				if strings.ContainsRune("<>^v", r) {
					return -1
				}
				return r
			}, controls.Down)
		}
	}
	if captured {
		controls.Pressed, controls.Clicked, controls.MouseDown = false, false, false
		controls.RightPressed, controls.RightDown, controls.MiddlePressed = false, false, false
		if !wheelZoom {
			controls.Wheel = 0
		}
	}
	if in.Clicked || !in.MouseDown {
		if v.uiLeft == -3 {
			v.uiLeft = 0
		}
	}
	return controls, keyboardCapture || captured || in.HasKey(platform.KeyEscape) || hasChar(in, 'o')
}

func (a *App) updateGameMenu(in *platform.Input, w, h int) {
	if a.menuPending {
		if a.clock >= a.menuDeadline {
			a.backToLoginID(12082)
		}
		return
	}
	if a.menuConfirm.Visible {
		if a.menuConfirm.Update(in, w, h) == ui.MessageOK {
			if a.screen != screenWorld {
				if a.menuIntent == ui.MenuExit {
					a.Quit = true
				}
				a.menuOpen = false
				return
			}
			if a.world == nil {
				return
			}
			if err := a.world.Send(proto.LogoutPacket()); err != nil {
				a.backToLoginID(12083)
				return
			}
			a.menuPending, a.menuDeadline = true, a.clock+10
		}
		return
	}
	// Header dragging stays above every underlying window and owns release.
	width, height := a.gameMenu.Size()
	x, y := a.gameMenu.Origin(w, h)
	if a.windowDrag.position == &a.gameMenu.Position {
		a.updateWindowDrag(in, w, h)
		return
	}
	// Like the other native frames, a press anywhere on the window's surface
	// that no control takes moves it.
	if in.Pressed && a.gameMenu.FreeAt(in.MouseX, in.MouseY, w, h) {
		a.windowDrag = windowDrag{position: &a.gameMenu.Position, offsetX: in.MouseX - x, offsetY: in.MouseY - y, width: width, height: height}
		return
	}
	if !a.gameMenu.BindingCapture() && hasChar(in, 'o') {
		// Like Esc, the options key leaves a settings page for the main
		// options menu, discarding unsaved changes, and only closes the
		// window from there.
		if a.gameMenu.Page != ui.MenuMain {
			a.gameMenu.DiscardPage()
			a.applyClientSettings()
			return
		}
		a.closeGameMenu(in)
		return
	}
	previousPage := a.gameMenu.Page
	action := a.gameMenu.Update(in, w, h)
	if previousPage != a.gameMenu.Page && a.gameMenu.Page == ui.MenuGraphics && a.cfg.DisplayModes != nil {
		a.gameMenu.SetDisplayModes(a.cfg.DisplayModes())
		if a.cfg.CurrentDisplayMode != nil {
			a.gameMenu.SetCurrentDisplayMode(a.cfg.CurrentDisplayMode())
		}
	}
	switch action {
	case ui.MenuClose:
		a.menuOpen = false
	case ui.MenuCharacters, ui.MenuExit:
		if action == ui.MenuCharacters && a.screen != screenWorld {
			a.menuOpen = false
			return
		}
		if a.screen == screenWorld {
			// The options window stays open during the countdown, as native.
			a.startRelog(action)
			return
		}
		a.menuIntent = action
		text := "Return to the character screen?"
		if action == ui.MenuExit {
			text = "Exit the game?"
		}
		a.menuConfirm.Open(text, true)
	case ui.MenuChanged:
		a.applyClientSettings()
		if a.gameMenu.RendererNotice {
			a.gameMenu.RendererNotice = false
			a.systemMessage(7, 12625, nil)
		}
	case ui.MenuSave:
		a.applyClientSettings()
		// A refused change leaves its error up and is retried on the next OK.
		if !a.gameMenu.DisplayChanged() && a.gameMenu.DisplayError == "" || a.applyDisplaySettings() {
			a.saveClientSettings()
		} else {
			a.gameMenu.Open(ui.MenuGraphics)
		}
	}
}

func (a *App) MouseButtonsSwapped() bool { return a.clientSettings().SwapMouse }

func (a *App) clientSettings() ui.ClientSettings {
	if a.gameMenu != nil {
		if render.OpenGL() {
			return a.gameMenu.Supported.Limit(a.gameMenu.Settings)
		}
		return a.gameMenu.Settings
	}
	return ui.DefaultClientSettings()
}

func (a *App) applyClientSettings() {
	if a.wv != nil && a.wv.self != nil {
		settings := a.clientSettings()
		if settings.HideCloak != a.appliedHideCloak || settings.HideHelmet != a.appliedHideHelmet || settings.Costumes != a.appliedCostumes || settings.OtherCostumes != a.appliedOtherCostumes {
			a.appliedHideCloak, a.appliedHideHelmet, a.appliedCostumes = settings.HideCloak, settings.HideHelmet, settings.Costumes
			a.appliedOtherCostumes = settings.OtherCostumes
			a.refreshSelf(a.wv)
		}
	}
	if a.chatUI != nil {
		settings := a.clientSettings()
		a.chatUI.Rows = settings.ChatRows
		a.chatUI.Filters, a.chatUI.Transparent = settings.ChatFilters, settings.ChatTransparent
	}
	if a.sound != nil {
		s := a.clientSettings()
		a.sound.SetMix(s.Music, s.Effects, s.Ambient)
	}
	settings := a.clientSettings()
	if a.cfg.SetVSync != nil {
		a.cfg.SetVSync(settings.VSync)
	}
	for part := 0; part < ui.UIScaleCount; part++ {
		a.appliedUIScale[part] = settings.ScalePart(part)
	}
}

// settingsPath is the former settings.json, read once to migrate it.
func settingsPath() (string, error) {
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "shaiya-go", "settings.json"), err
}

// clientDefaults are the settings of the renderer in use.
func clientDefaults() ui.ClientSettings { return ui.DefaultSettingsFor(render.OpenGL()) }

func (a *App) loadClientSettings() {
	if !(a.cfg.RememberLayout || os.Getenv("GX_CONFIG_DIR") != "") || a.gameMenu == nil {
		return
	}
	value, migrated, err := readClientSettings()
	if errors.Is(err, os.ErrNotExist) {
		// No CONFIG.INI yet: start from the defaults and write them.
		a.gameMenu.Settings = clientDefaults()
		a.saveClientSettings()
		return
	}
	if err != nil {
		log.Printf("load settings: %v", err)
		return
	}
	if !value.Valid() {
		log.Print("load settings: invalid values")
		return
	}
	value.DisplayMode = platform.WindowMode(value.DisplayMode)
	if a.cfg.OverrideDisplay {
		value.DisplayMode, value.ScreenMode = platform.DisplayMode{}, platform.ScreenWindowed
	}
	a.gameMenu.Settings = value
	a.applyClientSettings()
	a.applyDisplaySettings()
	if migrated {
		a.saveClientSettings()
	}
}

// readClientSettings reads CONFIG.INI, or the former settings.json when the
// INI does not exist yet (migrated reports that case).
func readClientSettings() (value ui.ClientSettings, migrated bool, err error) {
	path, err := configINIPath()
	if err != nil {
		return value, false, err
	}
	data, err := os.ReadFile(path)
	if err == nil {
		value, err = decodeConfigINI(data)
		return value, false, err
	}
	if !errors.Is(err, os.ErrNotExist) {
		return value, false, err
	}
	legacy, e := settingsPath()
	if e != nil {
		return value, false, err
	}
	data, err = os.ReadFile(legacy)
	if err != nil {
		return value, false, err
	}
	value = clientDefaults()
	err = json.Unmarshal(data, &value)
	return value, true, err
}

func (a *App) saveClientSettings() {
	if !a.cfg.RememberLayout {
		return
	}
	path, err := configINIPath()
	if err == nil {
		value := a.clientSettings()
		if a.gameMenu != nil {
			value = a.gameMenu.SavedSettings()
		}
		var file *os.File
		file, err = os.CreateTemp(filepath.Dir(path), ".config-*")
		if err == nil {
			defer os.Remove(file.Name())
			_, err = file.Write(encodeConfigINI(value))
			closeErr := file.Close()
			if err == nil {
				err = closeErr
			}
			if err == nil {
				err = os.Rename(file.Name(), path)
			}
		}
	}
	if err != nil {
		log.Printf("save settings: %v", err)
	}
}

// gameMenuOwnsInput reports whether this frame's input belongs to the options
// window rather than to the screen behind it (character selection).
func (a *App) gameMenuOwnsInput(in *platform.Input, w, h int) bool {
	if a.menuPending || a.menuConfirm.Visible || a.gameMenu.DisplayPopupOpen() || a.gameMenu.BindingCapture() || a.windowDrag.position == &a.gameMenu.Position || hasChar(in, 'o') || in.HasKey(platform.KeyEscape) {
		return true
	}
	menuIn, mw, mh := a.userMenuInput(in, w, h)
	width, height := a.gameMenu.Size()
	x, y := a.gameMenu.Origin(mw, mh)
	return menuIn.MouseX >= x && menuIn.MouseX < x+width && menuIn.MouseY >= y && menuIn.MouseY < y+height
}

// FrameLimit is the player's frame cap in frames per second, 0 when unlimited.
func (a *App) FrameLimit() int {
	if a.clientSettings().FPSCap {
		return ui.FPSCapLimit
	}
	return 0
}
