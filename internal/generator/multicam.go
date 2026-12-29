package generator

import (
	"context"
	"image"
	"image/color"
	"math"

	"github.com/bradsec/gocamo/internal/config"
)

// MulticamGenerator creates patterns in the style of MultiCam and OCP: broad
// areas of the mid tones broken up by small, horizontally stretched islands,
// dark twigs and pale flecks. Every shape is a flat palette color.
type MulticamGenerator struct {
	guide *photoGuide
}

// Generate layers the accents over the islands over the broad areas.
func (pg *MulticamGenerator) Generate(ctx context.Context, cfg *config.Config, colors []color.RGBA) (image.Image, error) {
	pixelSize := cfg.AdjustBasePixelSize()
	columns, rows := cfg.Width/pixelSize, cfg.Height/pixelSize
	order := lightToDark(colors)
	shares := tonalShares(cfg, order, 0.13, 0.13)

	accents, base := splitTones(order, shares)
	layers := make([]layer, 0, len(accents)+2*len(base))
	add := func(index int, part float64, field func(x, y float64) float64) {
		layers = append(layers, layer{
			color: index,
			share: shares[index] * part,
			field: pg.guide.steer(index, columns, rows, zoom(1.4, field)),
		})
	}
	for i, index := range accents {
		if i == 0 {
			add(index, 1, twigField())
		} else {
			add(index, 1, fleckField())
		}
	}
	// Part of each mid tone appears as islands so the broad areas of the
	// other tones have structure at close range.
	islandPart := 0.45
	if len(base) == 1 {
		islandPart = 0
	}
	for _, index := range base {
		add(index, islandPart, islandField())
	}
	for _, index := range base {
		add(index, 1-islandPart, broadField())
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

// splitTones separates the palette into accents and mid tones. Four or more
// colors use the darkest and lightest as accents. Smaller palettes give up the
// light accent, then the choice of mid tones.
func splitTones(order []int, shares []float64) (accents, base []int) {
	last := len(order) - 1
	switch {
	case len(order) >= 4:
		return []int{order[last], order[0]}, order[1:last]
	case len(order) == 3:
		return []int{order[last]}, order[:last]
	case shares[order[0]] >= shares[order[last]]:
		return []int{order[last]}, order[:last]
	default:
		return []int{order[0]}, order[last:]
	}
}

// broadField shapes wide, flat areas whose edges fray into horizontal tongues.
func broadField() func(x, y float64) float64 {
	shape, fray := newNoiseSource(), newNoiseSource()
	return func(x, y float64) float64 {
		return shape.fractal(x/64, y/30, 3) + 0.45*fray.fractal(x/19, y/6, 3)
	}
}

// islandField shapes mid-size horizontal patches with uneven outlines.
func islandField() func(x, y float64) float64 {
	shape, warp := newNoiseSource(), newNoiseSource()
	return func(x, y float64) float64 {
		wy := y + 5*warp.fractal(x/14, y/14, 2)
		return shape.fractal(x/30, wy/11, 4)
	}
}

// twigField shapes thin, mostly horizontal strokes gathered into groups.
func twigField() func(x, y float64) float64 {
	ridge, group, warp := newNoiseSource(), newNoiseSource(), newNoiseSource()
	return func(x, y float64) float64 {
		wy := y + 7*warp.fractal(x/18, y/18, 3)
		crest := 1 - math.Abs(ridge.fractal(x/26, wy/9, 2))*3
		return crest + 2.2*group.fractal(x/24, wy/13, 3)
	}
}

// fleckField shapes small pale slivers.
func fleckField() func(x, y float64) float64 {
	shape, group := newNoiseSource(), newNoiseSource()
	return func(x, y float64) float64 {
		return shape.fractal(x/15, y/6, 3) + 0.8*group.at(x/40, y/26)
	}
}
