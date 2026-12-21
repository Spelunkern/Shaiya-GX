package mapgeometry

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
)

// PlayerMaskMap is true on contested PvP dungeons. Fields and PvE dungeons
// skip player mask checks. The shipped .svmap blocked cells are the walls.
func PlayerMaskMap(id uint16) bool {
	switch id {
	case 3, 4, 9, 10, 11, 55, 56, 57, 58, 65, 66, 67:
		return true
	}
	return false
}

// WalkMask is the .svmap occupancy grid: one bit per world unit, 1 = blocked.
// A missing or empty mask leaves every step open.
type WalkMask struct {
	size int32
	bits []byte
}

func LoadWalkMask(path string) (*WalkMask, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(data) < 4 {
		return nil, fmt.Errorf("svmap %s: short header", path)
	}
	size := int32(binary.LittleEndian.Uint32(data[:4]))
	if size <= 0 {
		return nil, fmt.Errorf("svmap %s: invalid size %d", path, size)
	}
	need := int(size) * int(size) / 8
	if len(data) < 4+need {
		return nil, fmt.Errorf("svmap %s: short mask", path)
	}
	bits := data[4 : 4+need]
	if len(bits) == 0 {
		return &WalkMask{}, nil
	}
	return &WalkMask{size: size, bits: append([]byte(nil), bits...)}, nil
}

// MaskFromGrid wraps an already loaded .svmap mask. The caller keeps ownership
// of bits; the mask is read-only after load.
func MaskFromGrid(size uint32, bits []byte) *WalkMask {
	if size == 0 || len(bits) == 0 || size > math.MaxInt32 {
		return nil
	}
	return &WalkMask{size: int32(size), bits: bits}
}

func (m *WalkMask) open() bool {
	return m == nil || m.size == 0 || len(m.bits) == 0
}

func maskTile(v float32) int32 {
	f := math.Trunc(float64(v))
	if math.IsNaN(f) || f < math.MinInt32 || f > math.MaxInt32 {
		return math.MinInt32
	}
	return int32(f)
}

func (m *WalkMask) blocked(x, z int32) bool {
	if m.open() {
		return false
	}
	if x < 0 || z < 0 || x >= m.size || z >= m.size {
		return true
	}
	i := uint64(z)*uint64(m.size) + uint64(x)
	if i/8 >= uint64(len(m.bits)) {
		return true
	}
	return m.bits[i/8]>>(i%8)&1 != 0
}

func (m *WalkMask) lineClear(ax, az, bx, bz int32) bool {
	if m.open() {
		return true
	}
	if m.blocked(ax, az) || m.blocked(bx, bz) {
		return false
	}
	dx, dz := abs32(bx-ax), abs32(bz-az)
	sx, sz := int32(1), int32(1)
	if ax > bx {
		sx = -1
	}
	if az > bz {
		sz = -1
	}
	if dx == 0 && dz == 0 {
		return true
	}
	if dx > dz {
		step := float32(float64(float32(dz)) / float64(float32(dx)) * float64(sz))
		x, z := ax+sx, float32(float64(float32(az))+float64(step))
		for range dx {
			if m.blocked(x, int32(z)) {
				return false
			}
			x += sx
			z = float32(float64(z) + float64(step))
		}
		return true
	}
	step := float32(float64(float32(dx)) / float64(float32(dz)) * float64(sx))
	z, x := az+sz, float32(float64(float32(ax))+float64(step))
	for range dz {
		if m.blocked(int32(x), z) {
			return false
		}
		z += sz
		x = float32(float64(x) + float64(step))
	}
	return true
}

// Walkable reports whether the cell containing x,z is open.
func (m *WalkMask) Walkable(x, z float32) bool {
	if m.open() {
		return true
	}
	return !m.blocked(maskTile(x), maskTile(z))
}

// NearestWalkable returns the closest walkable cell center to x,z.
func (m *WalkMask) NearestWalkable(x, z float32) (float32, float32, bool) {
	if m.Walkable(x, z) {
		return x, z, true
	}
	originX, originZ := maskTile(x), maskTile(z)
	bestDist := float32(0)
	var bestX, bestZ int32
	found := false
	for radius := int32(1); radius < m.size; radius++ {
		if found && float32(radius)*float32(radius) > bestDist {
			break
		}
		for dz := -radius; dz <= radius; dz++ {
			for dx := -radius; dx <= radius; dx++ {
				if abs32(dx) != radius && abs32(dz) != radius {
					continue
				}
				tx, tz := originX+dx, originZ+dz
				if m.blocked(tx, tz) {
					continue
				}
				cx, cz := float32(tx)+.5, float32(tz)+.5
				dist := (cx-x)*(cx-x) + (cz-z)*(cz-z)
				if !found || dist < bestDist {
					bestDist, bestX, bestZ, found = dist, tx, tz, true
				}
			}
		}
	}
	if !found {
		return x, z, false
	}
	return float32(bestX) + .5, float32(bestZ) + .5, true
}

// StepClear reports whether a player may move between two XZ samples.
func (m *WalkMask) StepClear(fromX, fromZ, toX, toZ float32) bool {
	if m.open() {
		return true
	}
	fx, fz, tx, tz := maskTile(fromX), maskTile(fromZ), maskTile(toX), maskTile(toZ)
	if m.blocked(fx, fz) {
		return !m.blocked(tx, tz)
	}
	if m.blocked(tx, tz) {
		return false
	}
	return m.lineClear(fx, fz, tx, tz)
}

func abs32(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}
