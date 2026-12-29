package generator

import (
	"context"
	"image"
	"image/color"
	"slices"

	"github.com/bradsec/gocamo/internal/config"
)

// BlocksGenerator creates hard-edged geometric patterns: rectangular slabs in
// three sizes that step down towards the edges of each colour region.
type BlocksGenerator struct {
	guide *photoGuide
}

// Generate layers the palette in order, with the first colour as the
// background, on a grid of base-pixel-sized cells.
func (pg *BlocksGenerator) Generate(ctx context.Context, cfg *config.Config, colors []color.RGBA) (image.Image, error) {
	pixelSize := cfg.AdjustBasePixelSize()
	shares := paletteShares(cfg, len(colors))

	layers := make([]layer, 0, len(colors))
	for index := range slices.Backward(colors) {
		layers = append(layers, layer{color: index, share: shares[index], field: slabField(pg.guide.pull(index, cfg.Width/pixelSize, cfg.Height/pixelSize))})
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

// slabField is constant across rectangular tiles, so every contour is made of
// straight horizontal and vertical runs. Each 12x12 block is split into slabs
// that are wide, tall, or quartered. The guide's pull is read once per slab to
// keep it whole.
func slabField(pull func(x, y float64) float64) func(x, y float64) float64 {
	const block = 12
	shape, split, level := newNoiseSource(), newNoiseSource(), newNoiseSource()
	return func(x, y float64) float64 {
		ix, iy := int64(x), int64(y)
		bx, by := ix/block, iy/block
		w, h := int64(block), int64(block)
		switch kind := split.value(bx, by); {
		case kind < 0.32:
			h = 4
		case kind < 0.64:
			w = 4
		case kind < 0.90:
			w, h = 6, 6
		default:
			w, h = 3, 3
		}
		tx, ty := ix/w, iy/h
		centreX, centreY := float64(tx*w)+float64(w)/2, float64(ty*h)+float64(h)/2
		return shape.fractal(centreX/30, centreY/30, 2) + 0.35*(level.value(tx+bx*977, ty+by*977)-0.5) + noiseSpread*pull(centreX, centreY)
	}
}
