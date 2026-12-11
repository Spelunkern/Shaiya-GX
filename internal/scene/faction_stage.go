package scene

import (
	"github.com/Spelunkern/Shaiya-GX/internal/clientlog"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// Native country selection (Game.exe 0x47cb70 / 0x47c870 / 0x47d460): the
// screen is drawn with a pixel orthographic camera, bottom-left origin, near 1,
// far 200. Everything 3D is scaled by 50 and placed per side at
// (W/5-3, H/2-0xa4) for the banner and (W/5-3, H/2-0xe0) for the effects.
const (
	factionScale       = 50
	factionBannerDrop  = 0xa4
	factionEffectDrop  = 0xe0
	factionBannerDepth = 100
	factionEffectDepth = 50
)

var factionBannerFiles = [2]string{
	"Entity/VAni/Loing_In_Flage_high.VANI",
	"Entity/VAni/F_Flog01_L.VANI",
}

// FactionStage draws the 3D parts of the country selection: the two animated
// banners and the Select.EFT pick effects.
type FactionStage struct {
	assets  *Assets
	banners [2]*vaniAsset
	full    *render.Mesh
	panel   *render.Mesh
	effects [4][]*Effect
	clock   float64
}

func LoadFactionStage(a *Assets) *FactionStage {
	s := &FactionStage{assets: a}
	for i, file := range factionBannerFiles {
		v, err := loadVani(a, file)
		if err != nil {
			clientlog.Warnf("faction banner %s: %v", file, err)
			continue
		}
		s.banners[i] = v
	}
	quad := func(v1 float32) *render.Mesh {
		return a.newMesh([]render.Vertex{
			{Pos: render.V3{-1, -1, 0}, UV: [2]float32{0, v1}},
			{Pos: render.V3{-1, 1, 0}, UV: [2]float32{0, 0}},
			{Pos: render.V3{1, 1, 0}, UV: [2]float32{1, 0}},
			{Pos: render.V3{1, -1, 0}, UV: [2]float32{1, v1}},
		}, []uint32{0, 1, 2, 0, 2, 3})
	}
	s.full, s.panel = quad(1), quad(664.0/1024)
	return s
}

func (s *FactionStage) Close() {
	if s == nil {
		return
	}
	for _, b := range s.banners {
		if b != nil {
			b.close()
		}
	}
	s.full.Delete()
	s.panel.Delete()
}

// Pick starts the effects of a chosen country: sequence n is the persistent
// one of that side and n+2 the burst, which replaces the earlier bursts
// (0x47d5e0 clears both burst lists before spawning).
func (s *FactionStage) Pick(country int) {
	if s == nil || country < 0 || country > 1 {
		return
	}
	s.effects[2], s.effects[3] = nil, nil
	for _, seq := range []int{country, 2 + country} {
		x, err := LoadEffect(s.assets, "Effect/select.EFT", seq)
		if err != nil {
			clientlog.Warnf("select.EFT: %v", err)
			return
		}
		// Authored velocities are local units; the native world matrix scales
		// them with the offsets.
		x.VelocityFollowsBasis = true
		s.effects[seq] = append(s.effects[seq], x)
	}
}

// Clear drops every running effect.
func (s *FactionStage) Clear() {
	if s != nil {
		s.effects = [4][]*Effect{}
	}
}

func (s *FactionStage) Update(dt float64) {
	if s == nil {
		return
	}
	s.clock += dt
	for i, list := range s.effects {
		kept := list[:0]
		for _, x := range list {
			x.Update(float32(dt))
			if !x.Done() {
				kept = append(kept, x)
			}
		}
		s.effects[i] = kept
	}
}

// sideX is the banner/effect column of a side: the original puts the first
// side at a fifth of the width and the second at a fifth from the right.
func factionSideX(w, side int, swapped bool) int {
	if (side == 0) != swapped {
		return w/5 - 3
	}
	return w - w/5 - 3
}

// Backdrop is one 2D layer drawn through the 3D camera, in pixels from the
// top-left corner.
type FactionLayer struct {
	Tex        *render.Texture
	X, Y, W, H int
	Panel      bool
}

// Draw renders the layers, banners and effects with the native orthographic
// camera. The layers go first without depth, as the original draws them
// before the 3D pass.
func (s *FactionStage) Draw(r *render.Scene3D, w, h int, layers []FactionLayer) {
	if s == nil {
		return
	}
	ortho := render.OrthoOffCenterLH(0, float32(w), 0, float32(h), 1, 200)
	r.Proj, r.SkyProj, r.View = ortho, ortho, render.Identity()
	r.FogStart, r.FogEnd = 0, 0
	r.LightDir = render.V3{0, 0, 1}
	r.Begin()
	r.BeginSky()
	for _, l := range layers {
		mesh := s.full
		if l.Panel {
			mesh = s.panel
		}
		hw, hh := float32(l.W)/2, float32(l.H)/2
		world := render.M4{hw, 0, 0, 0, 0, hh, 0, 0, 0, 0, 1, 0, float32(l.X) + hw, float32(h-l.Y) - hh, factionBannerDepth + 50, 1}
		r.DrawTinted(mesh, l.Tex, world, [4]float32{1, 1, 1, 1}, l.Panel, false)
	}
	r.EndSky()
	for side, v := range s.banners {
		if v == nil {
			continue
		}
		x, y := float32(factionSideX(w, side, false)), float32(h/2-factionBannerDrop)
		v.worlds = []render.M4{{factionScale, 0, 0, 0, 0, factionScale, 0, 0, 0, 0, factionScale, 0, x, y, factionBannerDepth, 1}}
		v.draw(r, s.clock)
	}
	r.End()
	for i, list := range s.effects {
		x := float32(factionSideX(w, i%2, false))
		y := float32(h/2 - factionEffectDrop)
		for _, e := range list {
			// 0x47d460 initialises each effect with forward (0,0,-1) and up (0,1,0).
			e.SetScaledTransform(render.Basis(render.V3{x, y, factionEffectDepth}, render.V3{0, 0, -1}, render.V3{0, 1, 0}), factionScale)
			e.Draw(r)
		}
	}
}
