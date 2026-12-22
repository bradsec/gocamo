package generator

import (
	"cmp"
	"context"
	"image"
	"image/color"
	"slices"

	"github.com/bradsec/gocamo/pkg/config"
)

// unpainted marks a canvas position no layer has claimed yet.
const unpainted = -1

// maxCoverageSamples bounds the work spent finding a layer's threshold.
const maxCoverageSamples = 1 << 16

// canvas holds one palette index per position. Painting runs from the topmost
// layer down: a layer only claims unpainted positions, so its final coverage
// is known as soon as it is painted.
type canvas struct {
	width, height int
	cells         []int32
}

func newCanvas(width, height int) *canvas {
	c := &canvas{width: width, height: height, cells: make([]int32, width*height)}
	for i := range c.cells {
		c.cells[i] = unpainted
	}
	return c
}

// layer is one palette colour, the share of the image it should cover, and the
// field that shapes it. The highest field values are painted first.
type layer struct {
	color int
	share float64
	field func(x, y float64) float64
}

// paint claims each layer's share of the canvas, topmost layer first. Fields
// are sampled every step positions and interpolated in between, which gives
// smooth contours for step > 1 without evaluating noise at every pixel. The
// last layer fills whatever remains.
func (c *canvas) paint(ctx context.Context, step int, layers []layer) error {
	remaining := 0.0
	for _, l := range layers {
		remaining += l.share
	}

	for i, l := range layers {
		if i == len(layers)-1 {
			c.fill(l.color)
			return ctxErr(ctx)
		}
		samples, err := sampleField(ctx, c.width, c.height, step, l.field)
		if err != nil {
			return err
		}
		if remaining > 0 {
			if err := c.paintLayer(ctx, samples, l.color, l.share/remaining); err != nil {
				return err
			}
		}
		remaining -= l.share
	}
	return nil
}

// paintLayer paints the given fraction of the unpainted positions.
func (c *canvas) paintLayer(ctx context.Context, samples *fieldSamples, colorIndex int, fraction float64) error {
	threshold, ok := c.threshold(samples, fraction)
	if !ok {
		return nil
	}
	for y := range c.height {
		if y%64 == 0 {
			if err := ctxErr(ctx); err != nil {
				return err
			}
		}
		row := c.cells[y*c.width : (y+1)*c.width]
		for x := range row {
			if row[x] == unpainted && samples.at(x, y) >= threshold {
				row[x] = int32(colorIndex)
			}
		}
	}
	return nil
}

// threshold finds the field value exceeded by the given fraction of the
// unpainted positions, estimated from an evenly spread sample.
func (c *canvas) threshold(samples *fieldSamples, fraction float64) (float32, bool) {
	stride := max(1, len(c.cells)/maxCoverageSamples)
	// A stride that shares no factor with the width avoids sampling
	// the same few columns on every row.
	for stride > 1 && gcd(stride, c.width) != 1 {
		stride--
	}
	values := make([]float32, 0, len(c.cells)/stride+1)
	for i := 0; i < len(c.cells); i += stride {
		if c.cells[i] == unpainted {
			values = append(values, samples.at(i%c.width, i/c.width))
		}
	}
	count := int(fraction*float64(len(values)) + 0.5)
	if count == 0 {
		return 0, false
	}
	slices.Sort(values)
	return values[len(values)-min(count, len(values))], true
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// fill paints every unpainted position.
func (c *canvas) fill(colorIndex int) {
	for i, cell := range c.cells {
		if cell == unpainted {
			c.cells[i] = int32(colorIndex)
		}
	}
}

// fieldSamples is a field evaluated on a coarse lattice.
type fieldSamples struct {
	columns, step int
	values        []float32
}

func sampleField(ctx context.Context, width, height, step int, field func(x, y float64) float64) (*fieldSamples, error) {
	columns, rows := (width-1)/step+2, (height-1)/step+2
	s := &fieldSamples{columns: columns, step: step, values: make([]float32, columns*rows)}
	for y := range rows {
		if y%16 == 0 {
			if err := ctxErr(ctx); err != nil {
				return nil, err
			}
		}
		for x := range columns {
			s.values[y*columns+x] = float32(field(float64(x), float64(y)))
		}
	}
	return s, nil
}

// at interpolates the field at a canvas position.
func (s *fieldSamples) at(x, y int) float32 {
	i := y/s.step*s.columns + x/s.step
	if s.step == 1 {
		return s.values[i]
	}
	tx := float32(x%s.step) / float32(s.step)
	ty := float32(y%s.step) / float32(s.step)
	top := s.values[i] + (s.values[i+1]-s.values[i])*tx
	i += s.columns
	bottom := s.values[i] + (s.values[i+1]-s.values[i])*tx
	return top + (bottom-top)*ty
}

// quantiles returns, for each fraction, the value that share of the samples
// fall below.
func (s *fieldSamples) quantiles(fractions []float64) []float32 {
	stride := max(1, len(s.values)/maxCoverageSamples)
	values := make([]float32, 0, len(s.values)/stride+1)
	for i := 0; i < len(s.values); i += stride {
		values = append(values, s.values[i])
	}
	slices.Sort(values)
	result := make([]float32, len(fractions))
	for i, fraction := range fractions {
		result[i] = values[min(int(fraction*float64(len(values))), len(values)-1)]
	}
	return result
}

// render draws the canvas with each position scaled up to a scale x scale
// block.
func (c *canvas) render(ctx context.Context, colors []color.RGBA, scale int) (*image.NRGBA, error) {
	img := image.NewNRGBA(image.Rect(0, 0, c.width*scale, c.height*scale))
	for y := range c.height {
		if y%64 == 0 {
			if err := ctxErr(ctx); err != nil {
				return nil, err
			}
		}
		first := img.Pix[y*scale*img.Stride : (y*scale+1)*img.Stride]
		for x, cell := range c.cells[y*c.width : (y+1)*c.width] {
			p := colors[cell]
			for i := x * scale * 4; i < (x+1)*scale*4; i += 4 {
				first[i], first[i+1], first[i+2], first[i+3] = p.R, p.G, p.B, p.A
			}
		}
		for repeat := 1; repeat < scale; repeat++ {
			copy(img.Pix[(y*scale+repeat)*img.Stride:], first)
		}
	}
	return img, nil
}

// applyEffects adds the optional -noise and -edge texture.
func applyEffects(img *image.NRGBA, cfg *config.Config, colors []color.RGBA, pixelSize int) {
	if cfg.AddNoise {
		addNoiseNRGBA(img, colors)
	}
	if cfg.AddEdge {
		addEdgeDetailsNRGBA(img, pixelSize)
	}
}

// lightToDark returns palette indices ordered from lightest to darkest.
func lightToDark(colors []color.RGBA) []int {
	order := make([]int, len(colors))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		return cmp.Compare(luminance(colors[b]), luminance(colors[a]))
	})
	return order
}

// luminance is the Rec. 709 weighting scaled by 10000.
func luminance(c color.RGBA) int {
	return 2126*int(c.R) + 7152*int(c.G) + 722*int(c.B)
}

// tonalShares returns the share of the image each palette colour covers. An
// explicit -r value always wins. Otherwise the lightest and darkest colours
// get the given signature shares and the mid tones split the rest evenly.
func tonalShares(cfg *config.Config, order []int, lightest, darkest float64) []float64 {
	if cfg.RatiosString != "" && len(cfg.ColorRatios) == len(order) {
		return cfg.ColorRatios
	}
	shares := make([]float64, len(order))
	middle := len(order) - 2
	if middle <= 0 {
		for i := range shares {
			shares[i] = 1 / float64(len(shares))
		}
		return shares
	}
	for _, i := range order {
		shares[i] = (1 - lightest - darkest) / float64(middle)
	}
	shares[order[0]] = lightest
	shares[order[len(order)-1]] = darkest
	return shares
}

// paletteShares returns the configured ratios, or equal shares when none fit
// the palette.
func paletteShares(cfg *config.Config, numColors int) []float64 {
	if len(cfg.ColorRatios) == numColors {
		return cfg.ColorRatios
	}
	shares := make([]float64, numColors)
	for i := range shares {
		shares[i] = 1 / float64(numColors)
	}
	return shares
}
