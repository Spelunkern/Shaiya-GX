package world

import (
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

func guildGateSession(g *guild) *Session {
	s := &Session{char: &db.Character{ID: 990601, Name: "Gate"}, player: &ConnectedPlayer{}}
	s.player.guild.guild = g
	return s
}

func TestHousePortalGateFollowsTheOriginalOrder(t *testing.T) {
	for _, tc := range []struct {
		name string
		g    *guild
		want uint8
	}{
		{"no guild", nil, portalGuildOnly},
		{"unranked", &guild{Rank: grbUnranked, BuyHouse: 1, UseHouse: 1}, portalRankLimit},
		{"not bought", &guild{Rank: 5}, portalHouseNone},
		{"too new", &guild{Rank: 5, BuyHouse: 1, UseHouse: 0}, portalHouseNew},
		{"unpaid", &guild{Rank: 5, BuyHouse: 1, UseHouse: 2}, portalHouseFee},
		{"open", &guild{Rank: 5, BuyHouse: 1, UseHouse: 1}, 0},
		{"gm house ignores the ranking", &guild{Rank: grbUnranked, BuyHouse: 1, UseHouse: 1, gmHouse: true}, 0},
	} {
		if got := guildGateSession(tc.g).housePortalGate(); got != tc.want {
			t.Fatalf("%s: %d want %d", tc.name, got, tc.want)
		}
	}
}

func TestRankPortalGate(t *testing.T) {
	defer func() { grbNow = time.Now }()
	z := ZoneConfig{Schedule: []grbSlot{{Day: 0, Hour: 21, Hours: 1}}}
	sunday := func(h int) time.Time { return time.Date(2026, 11, 8, h, 30, 0, 0, time.Local) }
	g := &guild{Rank: grbUnranked}
	s := guildGateSession(g)
	grbNow = func() time.Time { return sunday(21) }
	if got := guildGateSession(nil).rankPortalGate(z); got != portalGuildOnly {
		t.Fatalf("no guild: %d", got)
	}
	grbNow = func() time.Time { return sunday(20) }
	if got := s.rankPortalGate(z); got != portalRankTime {
		t.Fatalf("closed: %d", got)
	}
	grbNow = func() time.Time { return sunday(21) }
	if got := s.rankPortalGate(z); got != 0 {
		t.Fatalf("open: %d", got)
	}
	window, _ := grbWindow(z.Schedule, grbNow())
	s.rankWindow = window
	if got := s.rankPortalGate(z); got != portalRankDone {
		t.Fatalf("second entry: %d", got)
	}
	s.rankWindow = window - 7*24*3600
	if got := s.rankPortalGate(z); got != 0 {
		t.Fatalf("next week: %d", got)
	}
}
