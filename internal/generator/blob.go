package generator

import (
	"context"
	"image"
	"image/color"
	"slices"

	"github.com/bradsec/gocamo/internal/config"
)

// BlobGenerator creates smooth rounded blobs of similar size, with none of the
// ragged edges or directional flow of the other patterns.
type BlobGenerator struct {
	guide *photoGuide
}

// Generate layers one field of blobs per colour in palette order, with the
// first colour as the background.
func (pg *BlobGenerator) Generate(ctx context.Context, cfg *config.Config, colors []color.RGBA) (image.Image, error) {
	pixelSize := cfg.AdjustBasePixelSize()
	shares := paletteShares(cfg, len(colors))

	layers := make([]layer, 0, len(colors))
	for index := range slices.Backward(colors) {
		layers = append(layers, layer{color: index, share: shares[index], field: pg.guide.steer(index, cfg.Width/pixelSize, cfg.Height/pixelSize, zoom(1.4, blobField()))})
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

// blobField uses a single noise frequency so every contour stays rounded. Two
// overlaid copies at an irrational angle hide the noise lattice.
func blobField() func(x, y float64) float64 {
	a, b := newNoiseSource(), newNoiseSource()
	return func(x, y float64) float64 {
		return a.at(x/13, y/13) + b.at((0.8*x-0.6*y)/15, (0.6*x+0.8*y)/15)
	}
}
