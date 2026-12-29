package generator

import (
	"context"
	"image"
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/bradsec/gocamo/internal/config"
)

// ChocolatechipGenerator creates desert bands strewn with highlighted pebbles.
type ChocolatechipGenerator struct{ guide *photoGuide }

// Generate offsets a light crescent under each dark pebble before painting sand.
func (g *ChocolatechipGenerator) Generate(ctx context.Context, cfg *config.Config, colors []color.RGBA) (image.Image, error) {
	order := lightToDark(colors)
	shares := tonalShares(cfg, order, .38, .035)
	if len(order) == 2 && cfg.RatiosString == "" {
		shares[order[0]], shares[order[1]] = .965, .035
	}
	p := newSpotPainter(cfg, g.guide, shares)
	dark, light := order[len(order)-1], order[0]
	// Leave room for sand when the palette calls for dense pebbles.
	offset := min(.55, .08/shares[dark])
	for p.left[dark] > 0 {
		x, y := p.centre(dark)
		for range 2 + rand.IntN(5) {
			r := p.unit * (.85 + 1.6*rand.Float64())
			a := rand.Float64() * math.Pi
			p.shape(ctx, dark, x, y, r, .7*r, a)
			p.shape(ctx, light, x-r*offset, y-r*offset*.67, r, .72*r, a)
			if p.left[dark] <= 0 {
				break
			}
			x += (rand.Float64() - .5) * p.unit * 13
			y += (rand.Float64() - .5) * p.unit * 11
		}
		if err := ctxErr(ctx); err != nil {
			return nil, err
		}
	}
	b := int(p.unit)
	var layers []layer
	for _, i := range order[:len(order)-1] {
		n := newNoiseSource()
		field := func(x, y float64) float64 {
			return n.fractal(x/63, y/17, 2)
		}
		layers = append(layers, layer{i, float64(max(0, p.left[i])), g.guide.steer(i, p.width/b, p.height/b, zoom(0.75, field))})
	}
	if err := p.paint(ctx, b, layers); err != nil {
		return nil, err
	}
	return finishPattern(ctx, p.canvas, cfg, colors, 1)
}
