package skilltiming

import "time"

// ClipFloor returns the dedicated instant animation duration for skillID.
// The caller uses the active definition to decide whether the cast path applies.
// Weapon swings and skills without a generated clip return zero.
func ClipFloor(skillID uint16) time.Duration {
	// Local patch: the fighter spin loops its 200 ms clip for the whole
	// two-second channel, and that channel is the action's real length.
	if Spin(skillID) {
		return SpinDuration
	}
	return time.Duration(clipMilliseconds[skillID]) * time.Millisecond
}
