package world

import "testing"

func TestLaddersComeFromTheSvmapPoints(t *testing.T) {
	s, _ := forgeRuleSession(t)
	s.char.MapID = 61234 // not one of the original maps in the embedded catalog
	registerMapLadders(61234, [][3]float32{{100, 10, 200}, {300, 50, 400}})
	defer registerMapLadders(61234, nil)

	for _, c := range []struct {
		name    string
		index   int
		x, y, z float32
		want    bool
	}{
		{"beside the base", 0, 101, 10.5, 200, true},
		{"high on the guide", 0, 100.5, 30, 200, true},
		{"second point", 1, 300, 55, 401, true},
		{"too far sideways", 0, 110, 12, 200, false},
		{"below the base", 0, 100, 5, 200, false},
		{"above any guide", 0, 100, 70, 200, false},
		{"no such guide", 2, 100, 10, 200, false},
		{"wrong guide", 1, 100, 10, 200, false},
	} {
		if got := s.nearLadder(c.index, c.x, c.y, c.z); got != c.want {
			t.Errorf("%s: nearLadder = %v, want %v", c.name, got, c.want)
		}
	}
}
