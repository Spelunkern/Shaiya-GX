package world

import (
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/skilltiming"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
	"testing"
	"time"
)

func TestSpinChannelCannotBeReplacedBeforeItEnds(t *testing.T) {
	s := cadenceSession(t, 0)
	defs := db.MustDefs()
	delete(defs.Skills, db.SkillKey{SkillID: 64001, Level: 1})
	delete(defs.Skills, db.SkillKey{SkillID: 64002, Level: 1})
	for i, id := range []uint16{38, 156} {
		defs.Skills[db.SkillKey{SkillID: id, Level: 1}] = &db.SkillDef{SkillID: id, SkillLevel: 1, TypeEffect: 1, TypeDetail: 21, TargetType: 6, ResetTimeSeconds: 10, SPCost: 5}
		s.skills[i] = db.CharacterSkill{SkillID: id, Level: 1, Number: uint8(i + 1)}
	}
	s.char.MaxSP, s.char.CurrentSP = 100, 100
	cast := func(n uint8) { s.handleUseSkill(packet.SkillUse, proto.UseSkillPacket(n, 0, false)) }
	cast(1)
	if s.lastSkillID != 38 || s.char.CurrentSP != 95 {
		t.Fatal("first spin not committed", s.lastSkillID, s.char.CurrentSP)
	}
	if s.clipFloor != skilltiming.SpinDuration {
		t.Fatalf("local patch: spin clip floor %v, want %v", s.clipFloor, skilltiming.SpinDuration)
	}
	contact := s.lastActionAt.Add(skilltiming.SpinContact + time.Millisecond)
	if s.skillActionReady(&db.SkillDef{SkillID: 156, TypeEffect: 1, TargetType: 6}, contact) {
		t.Fatal("a distinct spin replaced the channel after contact")
	}
	if s.skillActionReady(&db.SkillDef{SkillID: 40, TypeEffect: 3, TargetType: 6}, contact) {
		t.Fatal("an instant area replaced the channel")
	}
	cast(2)
	if s.pendingCombo != nil || s.lastSkillID != 38 || s.char.CurrentSP != 95 {
		t.Fatal("early follow-up was queued or committed", s.lastSkillID, s.char.CurrentSP)
	}
	after := s.lastActionAt.Add(skilltiming.SpinDuration + time.Millisecond)
	if !s.skillActionReady(&db.SkillDef{SkillID: 156, TypeEffect: 1, TargetType: 6}, after) {
		t.Fatal("the next skill stayed blocked after the channel")
	}
}

// Local patch: basic attacks respect the previous skill's own animation floor,
// so a swing cannot cut the tail of a spin channel.
func TestBasicAttackWaitsForTheSpinChannel(t *testing.T) {
	s := cadenceSession(t, 0)
	now := time.Now()
	s.lastActionAt, s.clipFloorAt, s.clipFloor = now, now, skilltiming.SpinDuration
	s.nextBasicAttackAt = now.Add(500 * time.Millisecond)
	if s.basicAttackReady(now.Add(time.Second)) {
		t.Fatal("a basic attack cut the spin channel")
	}
	if !s.basicAttackReady(now.Add(skilltiming.SpinDuration + time.Millisecond)) {
		t.Fatal("the basic attack stayed blocked after the channel")
	}
}
