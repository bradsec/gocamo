package generator

import (
	"context"
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/bradsec/gocamo/internal/config"
)

// WoodlandGenerator creates patterns in the style of US M81 woodland: large
// interlocking blobs with smooth, rounded outlines, a pale base showing through
// the gaps, and winding branch-like strokes of the darkest colour on top.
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
		layers = append(layers, layer{color: index, share: shares[index], field: pg.guide.steer(index, cfg.Width/pixelSize, cfg.Height/pixelSize, zoom(0.85, field))})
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

// lobeField shapes the large masses. Few octaves keep the outlines rounded,
// and bending the coordinates pulls the blobs into the hooked, bulging lobes
// typical of M81.
func lobeField() func(x, y float64) float64 {
	shape, warpX, warpY := newNoiseSource(), newNoiseSource(), newNoiseSource()
	return func(x, y float64) float64 {
		wx := x + 17*warpX.fractal(x/27, y/27, 2)
		wy := y + 17*warpY.fractal(x/27, y/27, 2)
		return shape.fractal(wx/44, wy/36, 2)
	}
}

// branchField shapes the dark strokes: the crest lines of a warped noise field
// form winding limbs, and a second field breaks them into separate pieces that
// swell and taper with rounded ends.
func branchField() func(x, y float64) float64 {
	ridge, gate, warpX, warpY := newNoiseSource(), newNoiseSource(), newNoiseSource(), newNoiseSource()
	return func(x, y float64) float64 {
		wx := x + 14*warpX.fractal(x/24, y/24, 2)
		wy := y + 14*warpY.fractal(x/24, y/24, 2)
		crest := 1 - math.Abs(ridge.at(wx/46, wy/38))*2.6
		return crest + 1.7*gate.fractal(wx/30, wy/26, 2)
	}
}
