package app

func (a *App) drawCastBar(w, h int) {
	v := a.wv
	if v == nil || a.state.Self.Dead || v.self == nil {
		return
	}
	left, total, casting := v.self.CastTiming()
	if !casting {
		return
	}
	if x, y, projected := castBarOrigin(v.pos, a.scene3d.View, a.scene3d.Proj, w, h); projected {
		a.hud.DrawCast(a.sprites, a.white, x, y, left, total)
	}
}
