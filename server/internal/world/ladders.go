package world

import (
	"math"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/mapgeometry"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
)

// serverLadder is the climb the client announced. The client owns the climb
// itself; World only checks it stays beside the native ladder placement and
// relays the state to viewers.
type serverLadder struct {
	Active bool
	Index  int
	Mode   uint8
}

func buildLadderState(id uint32, index uint16, mode uint8) []byte {
	w := packet.New(packet.Opcode(proto.GXLadder))
	w.U32(id)
	w.U16(index)
	w.U8(mode)
	return w.MustFinish()
}

func (s *Session) notifyLadder() {
	if s.char == nil {
		return
	}
	m := &s.movement
	mode := mapgeometry.LadderDetach
	if m.ladder.Active {
		mode = m.ladder.Mode
	}
	if s.player != nil {
		s.player.mu.Lock()
		s.player.ladderIndex, s.player.ladderMode = uint16(m.ladder.Index), mode
		s.player.mu.Unlock()
	}
	frame := buildLadderState(s.char.ID, uint16(m.ladder.Index), mode)
	s.send(frame, "GX ladder")
	s.sendToViewers(frame, "GX ladder (view)")
}

// nearLadder bounds a climbing position by the native ladder placement.
func (s *Session) nearLadder(index int, x, y, z float32) bool {
	points := mapLadders(realMap(s.char.MapID))
	if index < 0 || index >= len(points) {
		return false
	}
	p := points[index]
	if y < p[1]-1.5 || y > p[1]+ladderHeight {
		return false
	}
	return math.Hypot(float64(x-p[0]), float64(z-p[2])) <= ladderReach
}

func (s *Session) handleLadder(p []byte) {
	if len(p) != 5 || s.char == nil {
		return
	}
	index := int(uint16(p[2]) | uint16(p[3])<<8)
	mode := p[4]
	if mode > mapgeometry.LadderDown {
		return
	}
	now := time.Now()
	if err := s.initPlayerMovement(now); err != nil {
		return
	}
	m := &s.movement
	if mode == mapgeometry.LadderDetach {
		if m.ladder.Active {
			m.ladderExitUntil = now.Add(time.Second)
		}
		m.ladder.Active = false
		m.motion = 0
		m.fallPeak = m.pos[1]
		s.notifyLadder()
		return
	}
	if s.dead || s.compelled() || s.mounted || s.player != nil && s.player.IsSitting() || s.movementSpeed() == 0 ||
		!s.nearLadder(index, m.pos[0], m.pos[1], m.pos[2]) {
		m.ladder.Active = false
		s.notifyLadder()
		return
	}
	if !m.ladder.Active || m.ladder.Index != index {
		// Original maps also know the guide's facing; other maps keep the
		// facing the client reported.
		if ladders := mapgeometry.NativeLadders(realMap(s.char.MapID)); index < len(ladders) {
			normal := ladders[index].Normal
			m.direction = uint16(int(math.Atan2(-float64(normal[0]), -float64(normal[2])) * 65536 / (2 * math.Pi)))
		}
		m.jumping, m.falling = false, false
		s.cancelMove()
		s.autoAttack = false
	}
	if now.Before(s.attackMoveUntil) {
		mode = mapgeometry.LadderHold
	}
	m.ladder = serverLadder{Active: true, Index: index, Mode: mode}
	m.motion = 0
	if mode == mapgeometry.LadderUp {
		m.motion = 1
	}
	if mode == mapgeometry.LadderDown {
		m.motion = 2
	}
	s.notifyLadder()
}

func registerMapLadders(mapID uint16, points [][3]float32) {
	realm.gridsMu.Lock()
	if realm.ladders == nil {
		realm.ladders = map[uint16][][3]float32{}
	}
	realm.ladders[mapID] = points
	realm.gridsMu.Unlock()
}

func mapLadders(mapID uint16) [][3]float32 {
	realm.gridsMu.RLock()
	defer realm.gridsMu.RUnlock()
	return realm.ladders[mapID]
}

// Guides of the original maps are at most 25 units tall; the server bounds
// the climb by speed, so the base point alone says where a ladder stands.
const (
	ladderReach  = 3.5
	ladderHeight = 27
)
