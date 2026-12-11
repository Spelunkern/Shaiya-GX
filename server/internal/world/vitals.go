package world

// vitals are a player's pools as its own session computes them, with buffs,
// passives and equipment: what other players' bars must show.
type vitals struct{ hp, maxHP, mp, maxMP, sp, maxSP uint32 }

// publishVitals refreshes what others see. A change reaches the party at once:
// the current pools, and the maximums (0x051F) when those moved.
func (s *Session) publishVitals() {
	p := s.player
	if p == nil || s.char == nil {
		return
	}
	st := s.stats()
	now := vitals{st.CurrentHP, st.MaxHP, st.CurrentMP, st.MaxMP, st.CurrentSP, st.MaxSP}
	p.mu.Lock()
	was, known := p.vitals, p.vitalsKnown
	p.vitals, p.vitalsKnown = now, true
	p.mu.Unlock()
	if !known || was == now {
		return
	}
	if was.maxHP != now.maxHP || was.maxMP != now.maxMP || was.maxSP != now.maxSP {
		partyMu.Lock()
		var members []*ConnectedPlayer
		if pt := partyOf(p); pt != nil {
			members = append(members, pt.members...)
		}
		partyMu.Unlock()
		for _, m := range members {
			if m != p {
				m.Send(buildMaxHPMPSP(s.char, &st), "0x051F party member maximums")
			}
		}
	}
	s.partyPools()
}

// seenVitals is the last published value; before the first one (a player
// without a running session) it is derived from the equipment alone.
func (p *ConnectedPlayer) seenVitals() vitals {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.vitalsKnown {
		return p.vitals
	}
	ch := p.character
	st := StatsFor(&ch, GetEquipmentStats(p.items))
	return vitals{st.CurrentHP, st.MaxHP, st.CurrentMP, st.MaxMP, st.CurrentSP, st.MaxSP}
}
