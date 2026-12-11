package render

import (
	"math"
	"math/rand/v2"
	"testing"
)

func TestMulPreservesAccumulationOrder(t *testing.T) {
	random := rand.New(rand.NewPCG(17, 21))
	for range 1000 {
		var a, b M4
		for i := range a {
			a[i], b[i] = random.Float32()*64-32, random.Float32()*64-32
		}
		got := a.Mul(b)
		for row := range 4 {
			for col := range 4 {
				var want float32
				for k := range 4 {
					want += a[row*4+k] * b[k*4+col]
				}
				if math.Float32bits(got[row*4+col]) != math.Float32bits(want) {
					t.Fatalf("element (%d,%d) is %g, want %g", row, col, got[row*4+col], want)
				}
			}
		}
	}
}

func TestMulAffineMatchesFullProduct(t *testing.T) {
	check := func(a, b M4) {
		t.Helper()
		got, want := a.MulAffine(b), a.Mul(b)
		for i, v := range want {
			if got[i] != v && !(math.IsNaN(float64(got[i])) && math.IsNaN(float64(v))) {
				t.Fatalf("element %d: got %g, want %g for %v × %v", i, got[i], v, a, b)
			}
		}
	}
	rng := rand.New(rand.NewPCG(17, 21))
	matrix := func() M4 {
		m := Identity()
		for row := range 4 {
			for col := range 3 {
				m[4*row+col] = rng.Float32()*16 - 8
			}
		}
		return m
	}
	for range 1000 {
		check(matrix(), matrix())
	}
	a, b := matrix(), matrix()
	projection := PerspectiveFovLH(.8, 1.5, .1, 300)
	check(a, projection)
	check(projection, b)
	a[4] = float32(math.Inf(1))
	b[13] = float32(math.NaN())
	check(a, Identity())
	check(Identity(), b)
	a, b = Identity(), Identity()
	a[0], b[0] = math.MaxFloat32, 2
	check(a, b)
}
