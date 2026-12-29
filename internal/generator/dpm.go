package generator

import (
	"context"
	"image"
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/bradsec/gocamo/internal/config"
)

// DpmGenerator creates British DPM with curling hooks and hatched edges.
type DpmGenerator struct{ guide *photoGuide }

// Generate overlaps strokes from the darkest foreground down to the light base.
func (g *DpmGenerator) Generate(ctx context.Context, cfg *config.Config, colors []color.RGBA) (image.Image, error) {
	return paintStrokes(ctx, cfg, colors, g.guide, 0.22, 0.13, func(darkest bool) brushMark {
		grain := newNoiseSource()

		length, width := 19+rand.Float64()*18, 5+rand.Float64()*6
		if darkest {
			width *= .36
		}
		bend := length * (.55 + .52*rand.Float64())
		side := 1.0
		if rand.IntN(2) == 0 {
			side = -1
		}
		start := -.76 + .73*rand.Float64()
		return brushMark{length, width + bend + 13, rand.Float64() * 2 * math.Pi, func(x, y float64) bool {
			t := x / length
			if math.Abs(t) >= 1 {
				return false
			}
			offset := side*y - bend*t*t*(.77+.23*t) - .7*grain.at(x/8, .1)
			edge := math.Abs(offset) - width*math.Sqrt(1-t*t)*(1-.88*t)
			if edge <= 0 {
				return true
			}
			if darkest || offset > 0 || t < start || t > start+.68 || edge > 12 {
				return false
			}
			// Jitter each parallel bristle independently along one stretch of the outside curve.
			u := (x + length) / 2
			i := int64(u)
			delta := math.Abs(u - float64(i) - .23 - .54*grain.value(i, 0))
			reach := 3 + 6*grain.value(i, 1)
			return delta < .18 && edge < reach || grain.value(i, 2) > .65 && delta < .28 && math.Abs(edge-reach-2) < .55
		}}
	})
}
