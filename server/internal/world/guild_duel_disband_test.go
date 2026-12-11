package world

import "testing"

func TestDisbandReleasesAGuildDuel(t *testing.T) {
	a, b := &ConnectedPlayer{}, &ConnectedPlayer{}
	g := &guild{ID: 991001, members: map[uint32]*guildMember{1: {player: a}}}
	o := &guild{ID: 991002, members: map[uint32]*guildMember{2: {player: b}}}
	g.gd = guildDuel{state: gduelFighting, oppGuild: o.ID}
	o.gd = guildDuel{state: gduelFighting, oppGuild: g.ID}
	a.duel.gOpp, b.duel.gOpp = o.ID, g.ID
	guildMu.Lock()
	defer guildMu.Unlock()
	guildsByID[o.ID] = o
	defer delete(guildsByID, o.ID)
	guildDuelDisbandLocked(g)
	if a.duel.gOpp != 0 || b.duel.gOpp != 0 || o.gd.state != gduelNone || g.gd.state != gduelNone {
		t.Fatal("members stayed in the duel of a disbanded guild")
	}
}
