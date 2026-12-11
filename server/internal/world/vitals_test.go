package world

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

func TestOthersSeeTheSessionVitals(t *testing.T) {
	p := &ConnectedPlayer{character: db.Character{CurrentHP: 5}}
	p.vitals, p.vitalsKnown = vitals{hp: 900, maxHP: 1200}, true
	if v := p.seenVitals(); v.hp != 900 || v.maxHP != 1200 {
		t.Fatalf("viewers got %+v instead of the published vitals", v)
	}
}
