package generator

import (
	"context"
	"image"
	"image/color"
	"slices"

	"github.com/bradsec/gocamo/internal/config"
)

// VertikalkaGenerator creates Russian VSR-93 with long vertical tongues.
type VertikalkaGenerator struct{ guide *photoGuide }

// Generate layers elongated fields along a shared wavering flow.
func (g *VertikalkaGenerator) Generate(ctx context.Context, cfg *config.Config, colors []color.RGBA) (image.Image, error) {
	unit := cfg.AdjustBasePixelSize()
	order := lightToDark(colors)
	shares := tonalShares(cfg, order, 0.32, 0.18)

	warp := newNoiseSource()
	layers := make([]layer, 0, len(order))
	for _, index := range slices.Backward(order) {
		n := newNoiseSource()
		field := func(x, y float64) float64 {
			x += 8*warp.fractal(x/28, y/43, 3) + 1.2*warp.at(x/5, y/7)
			return n.fractal(x/15, y/84, 3)
		}
		layers = append(layers, layer{color: index, share: shares[index], field: g.guide.steer(index, cfg.Width/unit, cfg.Height/unit, zoom(0.78, field))})
	}
	c := newCanvas(cfg.Width, cfg.Height)
	if err := c.paint(ctx, unit, layers); err != nil {
		return nil, err
	}
	return finishPattern(ctx, c, cfg, colors, 1)
}
