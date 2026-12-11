package ui

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
)

func TestButtonsAnnounceTheirClick(t *testing.T) {
	clicks, closes := 0, 0
	in := &platform.Input{MouseX: 1, MouseY: 1, ButtonClicked: func() { clicks++ }, WindowClosed: func() { closes++ }}
	press := func(b *Button) {
		in.Pressed, in.Clicked = true, false
		b.Update(in)
		in.Pressed, in.Clicked = false, true
		b.Update(in)
	}
	press(&Button{HitW: 4, HitH: 4})
	press(&Button{HitW: 4, HitH: 4, Disabled: true})
	press(&Button{HitW: 4, HitH: 4, closesWindow: true})
	if clicks != 1 || closes != 1 {
		t.Fatal(clicks, closes)
	}
}
