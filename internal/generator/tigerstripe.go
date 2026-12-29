package generator

import (
	"context"
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/bradsec/gocamo/internal/config"
)

// TigerstripeGenerator creates Vietnam tiger stripes with torn edges and fine light traces.
type TigerstripeGenerator struct{ guide *photoGuide }

// Generate layers elongated fields along a shared wavering flow.
func (g *TigerstripeGenerator) Generate(ctx context.Context, cfg *config.Config, colors []color.RGBA) (image.Image, error) {
	unit := cfg.AdjustBasePixelSize()
	order := lightToDark(colors)
	shares := tonalShares(cfg, order, 0.045, 0.46)
	if len(order) > 2 {
		order[0], order[len(order)-2] = order[len(order)-2], order[0]
	}
	warp := newNoiseSource()
	layers := make([]layer, 0, len(order))
	for _, index := range slices.Backward(order) {
		n := newNoiseSource()
		field := func(x, y float64) float64 {
			// All tones follow the same folds. Offset the mid tones into the gaps.
			y += 8*warp.fractal(x/48, y/29, 3) + 1.3*warp.at(x/5, y/3)
			if index != order[len(order)-1] {
				y += 8
			}
			row := math.Floor(y / 18)
			dy := y - 18*row - 9
			width := 8*n.at(x/69, row+.37) + 2*n.at(x/18, row+.5)
			edge := math.Abs(dy)
			if index == order[len(order)-1] {
				// A narrow branch peels away from the main stripe.
				fork := dy - 5 - 5*n.at(x/31, row+.3)
				edge = min(edge, math.Abs(fork)+3)
			}
			if index == order[0] && len(order) > 2 {
				width *= .22
			}
			return width - edge + 1.3*n.at(x/3, y/2)
		}
		layers = append(layers, layer{color: index, share: shares[index], field: g.guide.steer(index, cfg.Width/unit, cfg.Height/unit, zoom(0.75, field))})
	}
	c := newCanvas(cfg.Width, cfg.Height)
	if err := c.paint(ctx, unit, layers); err != nil {
		return nil, err
	}
	return finishPattern(ctx, c, cfg, colors, 1)
}
