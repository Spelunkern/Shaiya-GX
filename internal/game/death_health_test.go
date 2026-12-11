package game

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
)

func TestKilledPlayerBarReachesZero(t *testing.T) {
	s := &State{Entities: map[uint32]*Entity{}}
	s.UserHealth = map[uint32]proto.TargetHealth{7: {User: 7, HP: 120, Max: 900}}
	w := proto.NewWriter(proto.CharacterDeath)
	w.U32(7)
	w.U8(1)
	w.U32(9)
	if _, err := s.Apply(w.Bytes()); err != nil {
		t.Fatal(err)
	}
	if h := s.UserHealth[7]; h.HP != 0 || h.Max != 900 {
		t.Fatalf("bar after death: %+v", h)
	}
}
