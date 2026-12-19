// Package skillrange shares spell launch/release reach with client prediction.
package skillrange

import "math"

const BodyAllowance float32 = 2.3

// Snowball is skill 193. Its authored AttackRange is 0, which collapses to a
// melee swing. Targeted ranged skills in the same catalog use 24.
const (
	Snowball      uint16 = 193
	SnowballRange uint8  = 24
)

type Position [3]float32

func Reach(base, targetSize float32) float32 {
	return max(0, base) + max(0, targetSize) + BodyAllowance
}
func Finite(p Position) bool {
	for _, v := range p {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return false
		}
	}
	return true
}

// Within measures on the ground plane, like the basic attack: World holds no
// floor geometry, so heights are client reports or hints.
func Within(a, b Position, radius float32) bool {
	if radius < 0 || math.IsNaN(float64(radius)) || math.IsInf(float64(radius), 0) {
		return false
	}
	var d float64
	for _, i := range []int{0, 2} {
		v := float64(a[i]) - float64(b[i])
		d += v * v
	}
	return d <= float64(radius)*float64(radius)
}
