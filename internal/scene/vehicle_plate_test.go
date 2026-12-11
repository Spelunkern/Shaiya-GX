package scene

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func TestRiderPlateStandsOverTheMount(t *testing.T) {
	v := &Vehicle{CreatureActor: &CreatureActor{Character: &Character{}}}
	v.World = render.Identity()
	v.World[13], v.visual.Height = 10, 2
	if top, ok := v.RiderPlateAnchor(); !ok || top[1] < 12.69 || top[1] > 12.71 {
		t.Fatal("rider plate", top, ok)
	}
	v.board = true
	if _, ok := v.RiderPlateAnchor(); ok {
		t.Fatal("a standing board must keep the foot height")
	}
}
