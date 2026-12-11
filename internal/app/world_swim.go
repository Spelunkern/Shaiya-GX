package app

// swimming reports the player's swim state with shore hysteresis, so terrain
// that wavers around the entry depth does not toggle the swim pose every frame.
func (v *worldView) swimming() bool {
	if v.world == nil {
		return false
	}
	v.swimHeld = v.world.SwimmingHeld(v.pos[0], v.pos[1], v.pos[2], v.swimHeld)
	return v.swimHeld
}
