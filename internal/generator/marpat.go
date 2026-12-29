package generator

import (
	"context"
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/bradsec/gocamo/internal/config"
)

// MarpatGenerator creates patterns in the style of MARPAT and CADPAT: large
// disruptive shapes whose edges dissolve into single-pixel and small
// rectangular digital texture.
type MarpatGenerator struct {
	guide *photoGuide
}

// Generate layers the palette in order, with the first colour as the dominant
// background, on a grid of base-pixel-sized cells.
func (pg *MarpatGenerator) Generate(ctx context.Context, cfg *config.Config, colors []color.RGBA) (image.Image, error) {
	pixelSize := cfg.AdjustBasePixelSize()

	shares := paletteShares(cfg, len(colors))
	if cfg.RatiosString == "" {
		shares = pg.getMarpatDefaultColorRatios(len(colors))
	}

	layers := make([]layer, 0, len(colors))
	for index := range slices.Backward(colors) {
		layers = append(layers, layer{color: index, share: shares[index], field: digitalTiles(pg.guide.steer(index, cfg.Width/pixelSize/marpatTile, cfg.Height/pixelSize/marpatTile, digitalField()))})
	}

	c := newCanvas(cfg.Width/pixelSize, cfg.Height/pixelSize)
	if err := c.paint(ctx, 1, layers); err != nil {
		return nil, err
	}
	img, err := c.render(ctx, colors, pixelSize)
	if err != nil {
		return nil, err
	}
	if err := applyEffects(ctx, img, cfg, colors, pixelSize); err != nil {
		return nil, err
	}
	return img, nil
}

// marpatTile is the width of one digital pixel in base pixels. It keeps the
// pattern in scale with the other types.
const marpatTile = 2

// digitalTiles holds a field constant across each digital pixel.
func digitalTiles(field func(x, y float64) float64) func(x, y float64) float64 {
	return func(x, y float64) float64 {
		return field(math.Floor(x/marpatTile), math.Floor(y/marpatTile))
	}
}

// digitalField combines a macro shape with per-tile jitter. The jitter only
// matters near a shape's edge, where it breaks the contour into pixels.
func digitalField() func(x, y float64) float64 {
	shape, detail := newNoiseSource(), newNoiseSource()
	wide, tall, single := newNoiseSource(), newNoiseSource(), newNoiseSource()
	return func(x, y float64) float64 {
		ix, iy := int64(x), int64(y)
		// Offsetting alternate rows and columns staggers the 2x1 and 1x2 tiles.
		jitter := wide.value((ix+iy%2)/2, iy) + tall.value(ix, (iy+ix%2)/2) + single.value(ix, iy) - 1.5
		return shape.fractal(x/26, y/34, 2) + 0.55*detail.at(x/7, y/7) + 0.24*jitter
	}
}

// getMarpatDefaultColorRatios returns marpat's default colour distribution ratios.
func (pg *MarpatGenerator) getMarpatDefaultColorRatios(numColors int) []float64 {
	switch numColors {
	case 4:
		return []float64{0.45, 0.30, 0.15, 0.10}
	case 3:
		return []float64{0.50, 0.35, 0.15}
	}
	ratios := make([]float64, numColors)
	for i := range ratios {
		ratios[i] = 1 / float64(numColors)
	}
	return ratios
}
