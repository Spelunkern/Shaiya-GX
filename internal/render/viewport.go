package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/gl"

var uiPixelScale = 1.0
var uiGroupAX, uiGroupAY, uiGroupK = 0.0, 0.0, 1.0

// SetUIScale tells InViewport how many framebuffer pixels one UI unit is.
func SetUIScale(k float64) { uiPixelScale = k }

// SetUIGroupScale draws later UI quads scaled around (ax, ay) in virtual units.
// k = 1 restores the shared interface scale.
func SetUIGroupScale(ax, ay, k float64) {
	if k == 0 {
		k = 1
	}
	uiGroupAX, uiGroupAY, uiGroupK = ax, ay, k
}

func mapUIGroup(x, y, w, h float32) (float32, float32, float32, float32) {
	if uiGroupK == 1 {
		return x, y, w, h
	}
	k := float32(uiGroupK)
	return float32(uiGroupAX) + (x-float32(uiGroupAX))*k, float32(uiGroupAY) + (y-float32(uiGroupAY))*k, w * k, h * k
}

// ClearBackground replaces only the colour buffer; world depth and later UI
// passes keep their state.
func (s *Scene3D) ClearBackground(color V3) {
	if gl.Active() {
		clearGL(color)
		return
	}
	s.vulkanFrame.SetBackground([4]float32{color[0], color[1], color[2], 1})
}

// InViewport draws a 3D UI region without clearing its background or changing
// the enclosing viewport/scissor. Coordinates are framebuffer pixels from top left.
//
// When the UI is drawn in a virtual window (SetUIScale != 1), x, y, w, h and
// screenHeight are virtual units and are converted to framebuffer pixels.
func (s *Scene3D) InViewport(x, y, w, h, screenHeight int, draw func()) {
	if gl.Active() {
		x, y, w, h = viewportRect(x, y, w, h, screenHeight)
		drawInViewport(x, y, w, h, draw)
		return
	}
	x, y, w, h = viewportRect(x, y, w, h, screenHeight)
	s.vulkanFrame.InViewport(x, y, w, h, draw)
}

func viewportRect(x, y, w, h, screenHeight int) (int, int, int, int) {
	if uiGroupK != 1 {
		gx, gy, gw, gh := mapUIGroup(float32(x), float32(y), float32(w), float32(h))
		x, y, w, h = int(gx+.5), int(gy+.5), max(1, int(gw+.5)), max(1, int(gh+.5))
	}
	if k := uiPixelScale; k != 1 {
		x0, y0 := int(float64(x)*k+.5), int(float64(y)*k+.5)
		x1, y1 := int(float64(x+w)*k+.5), int(float64(y+h)*k+.5)
		x, y, w, h, screenHeight = x0, y0, max(1, x1-x0), max(1, y1-y0), int(float64(screenHeight)*k+.5)
	}
	return x, screenHeight - y - h, w, h
}
