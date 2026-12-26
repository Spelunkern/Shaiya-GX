package effect

import "testing"

func TestMeteorGroundOffset(t *testing.T) {
	profile, ok := SkillMeteor(68)
	if !ok {
		t.Fatal("Meteor Strike profile missing")
	}
	if profile.GroundOffset != .422 {
		t.Fatalf("Meteor Strike ground offset = %v", profile.GroundOffset)
	}
	if profile.ImpactHeight != 0 {
		t.Fatalf("Meteor Strike impact height = %v", profile.ImpactHeight)
	}
}
