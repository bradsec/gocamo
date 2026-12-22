package generator

import (
	"math"
	"testing"
)

func TestNoiseSource_RangeAndRepeatability(t *testing.T) {
	n := newNoiseSource()
	for i := -500; i < 500; i++ {
		x, y := float64(i)*0.37, float64(i)*-0.71
		if v := n.at(x, y); v < -1.0001 || v > 1.0001 {
			t.Fatalf("at(%v, %v) = %v, outside [-1, 1]", x, y, v)
		}
		if v := n.fractal(x, y, 4); v < -1.0001 || v > 1.0001 {
			t.Fatalf("fractal(%v, %v) = %v, outside [-1, 1]", x, y, v)
		}
		if v := n.value(int64(i), int64(-i)); v < 0 || v >= 1 {
			t.Fatalf("value(%d, %d) = %v, outside [0, 1)", i, -i, v)
		}
		if n.at(x, y) != n.at(x, y) {
			t.Fatal("the same source returned different values for one point")
		}
	}
}

func TestNoiseSource_ContinuousAcrossLattice(t *testing.T) {
	n := newNoiseSource()
	const step = 1e-6
	for i := -20; i <= 20; i++ {
		x, y := float64(i), float64(i)*0.3+0.1
		if d := math.Abs(n.at(x-step, y) - n.at(x+step, y)); d > 1e-4 {
			t.Errorf("noise jumps by %v across x = %d", d, i)
		}
	}
}

func TestNoiseSource_SeedsDiffer(t *testing.T) {
	a, b := noiseSource{seed: 1}, noiseSource{seed: 2}
	for i := range 100 {
		x := float64(i) * 0.31
		if a.at(x, x) != b.at(x, x) {
			return
		}
	}
	t.Error("different seeds produced identical noise")
}

func TestLerp(t *testing.T) {
	for _, tt := range []struct{ a, b, t, want float64 }{
		{0, 10, 0, 0}, {0, 10, 1, 10}, {0, 10, 0.5, 5}, {-4, 4, 0.25, -2},
	} {
		if got := lerp(tt.a, tt.b, tt.t); got != tt.want {
			t.Errorf("lerp(%v, %v, %v) = %v, want %v", tt.a, tt.b, tt.t, got, tt.want)
		}
	}
}
