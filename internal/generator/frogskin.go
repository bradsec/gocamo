package generator

import (
	"context"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/bradsec/gocamo/internal/config"
)

// FrogskinGenerator creates clusters of rounded spots with offset patches.
type FrogskinGenerator struct{ guide *photoGuide }

// Generate merges rounded lobes around an occasional contrasting patch.
func (g *FrogskinGenerator) Generate(ctx context.Context, cfg *config.Config, colors []color.RGBA) (image.Image, error) {
	order := lightToDark(colors)
	p := newSpotPainter(cfg, g.guide, tonalShares(cfg, order, .44, .14))
	for k, i := range slices.Backward(order[1:]) {
		for p.left[i] > 0 {
			x, y := p.centre(i)
			r := p.unit * (4 + 6.5*rand.Float64())
			a := rand.Float64() * 2 * math.Pi
			sin, cos := math.Sincos(a)
			if k > 0 && rand.IntN(2) == 0 {
				px, py := x+.42*r*cos, y+.42*r*sin
				p.shape(ctx, order[k], px, py, .47*r, .29*r, a+.8)
				p.shape(ctx, order[k], px-.28*r*sin, py+.28*r*cos, .31*r, .24*r, a)
			}
			p.shape(ctx, i, x, y, r, .81*r, a)
			for range 2 + rand.IntN(4) {
				s, c := math.Sincos(rand.Float64() * 2 * math.Pi)
				radius := r * (.35 + .38*rand.Float64())
				p.shape(ctx, i, x+c*r*.78, y+s*r*.78, radius, .8*radius, a)
			}
			for range 1 + rand.IntN(3) {
				s, c := math.Sincos(rand.Float64() * 2 * math.Pi)
				radius := r * (.25 + .35*rand.Float64())
				p.shape(ctx, i, x+c*r*1.8, y+s*r*1.8, radius, .85*radius, a)
			}
			if err := ctxErr(ctx); err != nil {
				return nil, err
			}
		}
	}
	p.fill(order[0])
	return finishPattern(ctx, p.canvas, cfg, colors, 1)
}
