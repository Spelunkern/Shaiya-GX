package app

import (
	"os"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/data/effect"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

func TestDuelEffectsHoldOneSequence(t *testing.T) {
	dir := os.Getenv("SHAIYA_DATA")
	if dir == "" {
		t.Skip("external resources")
	}
	arc, err := archive.OpenDirectory(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	for _, file := range []string{"Effect/duel.EFT", "Effect/Guild.EFT"} {
		b, err := arc.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		l, err := effect.ParseEFT(b)
		if err != nil || len(l.Sequences) != 1 {
			t.Fatalf("%s: %v, %d sequences", file, err, len(l.Sequences))
		}
	}
}

func TestDuelMarkerLeavesWithTheDuel(t *testing.T) {
	a := inputApp()
	if a.wv == nil {
		a.wv = &worldView{}
	}
	marker, other := &scene.Effect{}, &scene.Effect{}
	a.wv.impacts = []skillImpact{{instance: other}, {instance: marker}}
	a.duel.effect = marker
	a.state.Duel.Phase = game.DuelFighting
	a.tickDuelMessages()
	if len(a.wv.impacts) != 2 {
		t.Fatal("marker left during the duel")
	}
	a.state.Duel.Phase = game.DuelNone
	a.tickDuelMessages()
	if len(a.wv.impacts) != 1 || a.wv.impacts[0].instance != other {
		t.Fatal("marker outlived the duel")
	}
}
