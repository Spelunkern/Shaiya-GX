package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/skilltiming"
	"testing"
)

func TestSpinChannelBlocksAnyFollowupUntilItEnds(t *testing.T) {
	a := inputApp()
	a.state.SelfID = 1
	a.state.Self.Speed = &proto.CharacterSpeed{Attack: 9}
	a.clock = 10
	a.markCombatAction()
	spin := sdata.Skill{Target: 6, Effect: 1}
	if floor := a.skillClipFloor(38, spin); floor != skilltiming.SpinDuration.Seconds() {
		t.Fatalf("local patch: spin floor is %.2fs, want 2s", floor)
	}
	a.skills.lastSkillID, a.skills.lastSkillAt = 38, 10
	a.skills.actionFloor = a.skillClipFloor(38, spin)
	if a.skillActionReady(156, spin) {
		t.Fatal("a distinct spin left the channel before contact")
	}
	a.clock = 10 + skilltiming.SpinContact.Seconds() + .05
	if a.skillActionReady(156, spin) || a.skillActionReady(40, sdata.Skill{Target: 6, Effect: 3}) {
		t.Fatal("contact opened an early replacement window")
	}
	a.clock = 10 + skilltiming.SpinDuration.Seconds() + .01
	if !a.skillActionReady(156, spin) {
		t.Fatal("the next skill stayed blocked after the channel")
	}
	a.markCombatAction()
	if a.skillActionReady(156, spin) {
		t.Fatal("a basic action must reset the channel floor")
	}
}
