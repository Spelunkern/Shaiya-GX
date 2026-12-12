package ui

import "github.com/Spelunkern/Shaiya-GX/internal/render"

// ItemStroke is the name-grade colour Game.exe 0x4a3400 draws behind a 32px
// item icon: Icon_stroke.dds, eight cells per row, one pixel larger on every
// side. A translucent (dragged) icon lets the colour through.
type ItemStroke struct {
	Tex   *render.Texture
	Grade uint8
}

func itemStrokeUV(grade uint8) UV {
	u, v := float32(grade%8)/8, float32(0)
	if grade >= 8 {
		v = .5
	}
	return UV{u, v, u + 1.0/8, v + .5}
}

// Draw goes before the icon. fade is 1 except while the icon itself fades out.
func (b ItemStroke) Draw(s render.QuadDrawer, x, y, size int, fade float32) {
	if b.Tex == nil || size <= 0 {
		return
	}
	pad := float32(size) / 32
	uv := itemStrokeUV(b.Grade)
	s.Draw(b.Tex, float32(x)-pad, float32(y)-pad, float32(size)+2*pad, float32(size)+2*pad,
		uv.U0, uv.V0, uv.U1, uv.V1, [4]float32{1, 1, 1, fade * 0xb2 / 255})
}
