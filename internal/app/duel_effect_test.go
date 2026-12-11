package app

import (
	"os"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/data/effect"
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
