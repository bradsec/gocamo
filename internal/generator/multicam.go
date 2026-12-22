package generator

import (
	"context"
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/bradsec/gocamo/pkg/config"
)

// MulticamGenerator creates patterns in the style of MultiCam and OCP: soft
// gradients between the mid tones, overlaid with small, crisp, horizontally
// stretched shapes, dark twigs and pale flecks.
type MulticamGenerator struct{}

// Generate paints the crisp shapes first and then blends the background
// gradient into every position they leave open.
func (pg *MulticamGenerator) Generate(ctx context.Context, cfg *config.Config, colors []color.RGBA) (image.Image, error) {
	pixelSize := cfg.AdjustBasePixelSize()
	order := lightToDark(colors)
	shares := tonalShares(cfg, order, 0.13, 0.13)

	accents, base := splitTones(order, shares)
	layers := make([]layer, 0, len(order)+1)
	open := 1.0
	for i, index := range accents {
		field := twigField()
		if i > 0 {
			field = fleckField()
		}
		layers = append(layers, layer{color: index, share: shares[index], field: field})
		open -= shares[index]
	}
	// Part of each mid tone appears as crisp islands so the gradient has
	// structure at close range; the rest goes into the gradient itself.
	const islandPart = 0.35
	gradient := make([]float64, len(base))
	for i, index := range base {
		gradient[i] = shares[index]
		if len(base) > 1 {
			layers = append(layers, layer{color: index, share: shares[index] * islandPart, field: islandField()})
			open -= shares[index] * islandPart
			gradient[i] *= 1 - islandPart
		}
	}

	// The background gets its own index one past the palette until blended.
	background := len(colors)
	layers = append(layers, layer{color: background, share: max(0, open)})
	c := newCanvas(cfg.Width, cfg.Height)
	if err := c.paint(ctx, pixelSize, layers); err != nil {
		return nil, err
	}
	img, err := c.render(ctx, append(slices.Clone(colors), colors[base[0]]), 1)
	if err != nil {
		return nil, err
	}
	if len(base) > 1 {
		if err := blendBackground(ctx, img, c, pixelSize, background, colors, base, gradient); err != nil {
			return nil, err
		}
	}
	applyEffects(img, cfg, colors, pixelSize)
	return img, nil
}

// splitTones separates the palette into crisp accents and gradient tones.
// Four or more colours use the darkest and lightest as accents. Smaller
// palettes give up the light accent, then the gradient.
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

// blendBackground replaces the background index with a smooth gradient through
// the base tones. Each tone's band is as wide as its share.
func blendBackground(ctx context.Context, img *image.NRGBA, c *canvas, pixelSize, background int, colors []color.RGBA, base []int, shares []float64) error {
	field := newNoiseSource()
	samples, err := sampleField(ctx, c.width, c.height, pixelSize, func(x, y float64) float64 {
		return field.fractal(x/75, y/42, 2)
	})
	if err != nil {
		return err
	}

	total := 0.0
	for _, s := range shares {
		total += s
	}
	// Each boundary sits where the field splits the tones by share.
	fractions := make([]float64, len(base)-1)
	cumulative := 0.0
	for i := range fractions {
		cumulative += shares[i] / total
		fractions[i] = cumulative
	}
	bounds := samples.quantiles(fractions)

	const softness = 0.11 // half-width of the blend around a boundary
	for y := range c.height {
		if y%64 == 0 {
			if err := ctxErr(ctx); err != nil {
				return err
			}
		}
		for x := range c.width {
			i := y*c.width + x
			if int(c.cells[i]) != background {
				continue
			}
			v := samples.at(x, y)
			p := colors[base[0]]
			for b, bound := range bounds {
				t := float64((v-bound)/(2*softness) + 0.5)
				p = mix(p, colors[base[b+1]], fade(min(1, max(0, t))))
			}
			o := i * 4
			img.Pix[o], img.Pix[o+1], img.Pix[o+2] = p.R, p.G, p.B
		}
	}
	return nil
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	channel := func(from, to uint8) uint8 {
		return uint8(math.Round(lerp(float64(from), float64(to), t)))
	}
	return color.RGBA{R: channel(a.R, b.R), G: channel(a.G, b.G), B: channel(a.B, b.B), A: 255}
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
