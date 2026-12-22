package generator

import (
	"context"
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/bradsec/gocamo/pkg/config"
)

// WoodlandGenerator creates patterns in the style of US M81 woodland: large
// interlocking lobes with ragged, flowing outlines, a pale base showing
// through the gaps, and thin branch-like strokes of the darkest colour on top.
type WoodlandGenerator struct {
	guide *photoGuide
}

// Generate layers the palette from the lightest colour at the back to the
// darkest at the front.
func (pg *WoodlandGenerator) Generate(ctx context.Context, cfg *config.Config, colors []color.RGBA) (image.Image, error) {
	pixelSize := cfg.AdjustBasePixelSize()
	order := lightToDark(colors)
	shares := tonalShares(cfg, order, 0.17, 0.17)

	layers := make([]layer, 0, len(order))
	for depth, index := range slices.Backward(order) {
		field := lobeField()
		if depth == len(order)-1 {
			field = branchField()
		}
		layers = append(layers, layer{color: index, share: shares[index], field: pg.guide.steer(index, cfg.Width/pixelSize, cfg.Height/pixelSize, field)})
	}

	c := newCanvas(cfg.Width, cfg.Height)
	if err := c.paint(ctx, pixelSize, layers); err != nil {
		return nil, err
	}
	img, err := c.render(ctx, colors, 1)
	if err != nil {
		return nil, err
	}
	if err := applyEffects(ctx, img, cfg, colors, pixelSize); err != nil {
		return nil, err
	}
	return img, nil
}

// lobeField shapes the large masses. Warping the coordinates turns plain
// noise islands into the hooked, tapering lobes typical of M81.
func lobeField() func(x, y float64) float64 {
	shape, warpX, warpY := newNoiseSource(), newNoiseSource(), newNoiseSource()
	return func(x, y float64) float64 {
		wx := x + 14*warpX.fractal(x/24, y/24, 3)
		wy := y + 14*warpY.fractal(x/24, y/24, 3)
		return shape.fractal(wx/44, wy/27, 4)
	}
}

// branchField shapes the dark strokes: the crest lines of a warped noise field
// form long twigs, and a second field breaks them into separate pieces of
// varying width.
func branchField() func(x, y float64) float64 {
	ridge, gate, warpX, warpY := newNoiseSource(), newNoiseSource(), newNoiseSource(), newNoiseSource()
	return func(x, y float64) float64 {
		wx := x + 12*warpX.fractal(x/20, y/20, 3)
		wy := y + 12*warpY.fractal(x/20, y/20, 3)
		crest := 1 - math.Abs(ridge.fractal(wx/52, wy/32, 2))*2.6
		return crest + 1.5*gate.fractal(wx/30, wy/20, 3)
	}
}
