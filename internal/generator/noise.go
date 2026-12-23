package generator

import (
	"math"
	"math/rand/v2"
)

// noiseSource is seeded gradient noise. Every generated layer draws its own
// source so layers are independent and no two images repeat.
type noiseSource struct {
	seed uint64
}

func newNoiseSource() noiseSource {
	return noiseSource{seed: rand.Uint64()}
}

// hash mixes lattice coordinates with the seed (splitmix64 finaliser).
func (n noiseSource) hash(x, y int64) uint64 {
	h := n.seed ^ uint64(x)*0x9e3779b97f4a7c15 ^ uint64(y)*0xc2b2ae3d27d4eb4f
	h = (h ^ h>>30) * 0xbf58476d1ce4e5b9
	h = (h ^ h>>27) * 0x94d049bb133111eb
	return h ^ h>>31
}

// value returns a repeatable pseudo-random number in [0, 1) for a lattice point.
func (n noiseSource) value(x, y int64) float64 {
	return float64(n.hash(x, y)>>11) / (1 << 53)
}

const diagonal = math.Sqrt2 / 2

// gradients are eight evenly spaced unit vectors.
var gradients = [8][2]float64{
	{1, 0}, {diagonal, diagonal}, {0, 1}, {-diagonal, diagonal},
	{-1, 0}, {-diagonal, -diagonal}, {0, -1}, {diagonal, -diagonal},
}

func (n noiseSource) corner(x, y int64, dx, dy float64) float64 {
	g := gradients[n.hash(x, y)>>61]
	return g[0]*dx + g[1]*dy
}

// at returns gradient noise in [-1, 1] that is zero at lattice points and
// smooth everywhere, including negative coordinates.
func (n noiseSource) at(x, y float64) float64 {
	fx, fy := math.Floor(x), math.Floor(y)
	ix, iy := int64(fx), int64(fy)
	dx, dy := x-fx, y-fy
	u, v := fade(dx), fade(dy)

	top := lerp(n.corner(ix, iy, dx, dy), n.corner(ix+1, iy, dx-1, dy), u)
	bottom := lerp(n.corner(ix, iy+1, dx, dy-1), n.corner(ix+1, iy+1, dx-1, dy-1), u)
	return lerp(top, bottom, v) * math.Sqrt2
}

// fractal sums octaves of noise, halving amplitude and roughly doubling
// frequency each time. The result stays in [-1, 1].
func (n noiseSource) fractal(x, y float64, octaves int) float64 {
	sum, amplitude, total := 0.0, 1.0, 0.0
	for range octaves {
		sum += n.at(x, y) * amplitude
		total += amplitude
		amplitude *= 0.5
		// The offset keeps the zeros at lattice points from lining up.
		x, y = x*2.03+17.31, y*2.03+9.73
	}
	return sum / total
}

// zoom enlarges a field's shapes by a factor. It brings each pattern to a
// similar shape size at the same base pixel size.
func zoom(factor float64, field func(x, y float64) float64) func(x, y float64) float64 {
	return func(x, y float64) float64 { return field(x/factor, y/factor) }
}

// fade is the quintic smoothing curve, which keeps contours free of creases.
func fade(t float64) float64 {
	return t * t * t * (t*(t*6-15) + 10)
}

// lerp linearly interpolates between a and b by t in [0, 1].
func lerp(a, b, t float64) float64 {
	return a + t*(b-a)
}
