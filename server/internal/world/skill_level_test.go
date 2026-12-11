package world

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

func TestSkillLevelsCannotBeSkipped(t *testing.T) {
	s, _ := potentialSession(t)
	s.char.Level, s.char.SkillPoint, s.char.Race, s.char.Class = 60, 100, 0, 5
	if err := db.SaveCharacter(s.char); err != nil {
		t.Fatal(err)
	}
	var id uint16
	for candidate := uint16(1); candidate < 600 && id == 0; candidate++ {
		d1, d3 := db.MustDefs().Skill(candidate, 1), db.MustDefs().Skill(candidate, 3)
		if d1 != nil && d3 != nil && db.MustDefs().Skill(candidate, 2) != nil && d1.ClassEligible[5] && d1.TypeShow != 0 && skillCountryAllows(d1.Country, 0) && d3.ReqLevel <= 60 {
			id = candidate
		}
	}
	if id == 0 {
		t.Skip("no three-level priest skill")
	}
	s.handleLearnSkill(proto.LearnSkillPacket(id, 1))
	points := s.char.SkillPoint
	s.handleLearnSkill(proto.LearnSkillPacket(id, 3))
	if len(s.skills) != 1 || s.skills[0].Level != 1 || s.char.SkillPoint != points {
		t.Fatalf("skipped a level: %+v, points %d", s.skills, s.char.SkillPoint)
	}
	s.handleLearnSkill(proto.LearnSkillPacket(id, 2))
	if s.skills[0].Level != 2 {
		t.Fatal("the next level was refused")
	}
}
