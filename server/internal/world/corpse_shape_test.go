package world

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
)

func TestShapeShowsACorpseToLateViewers(t *testing.T) {
	p := &ConnectedPlayer{}
	p.lifeState.Store(1)
	for _, alive := range []bool{true, false, true} {
		p.SetAlive(alive)
		shape, err := proto.DecodeUserShape(p.ShapePacket()[2:])
		if err != nil || (shape.Dead != 0) == alive {
			t.Fatalf("alive=%v dead=%d err=%v", alive, shape.Dead, err)
		}
	}
}
