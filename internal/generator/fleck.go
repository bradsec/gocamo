package generator

import (
	"cmp"
	"context"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/bradsec/gocamo/internal/config"
)

// FleckGenerator creates patterns in the style of German Flecktarn: rounded
// spots that merge into solid patches at the centre of each cluster and
// scatter into separate dots around its edge.
type FleckGenerator struct {
	guide *photoGuide
}

// Generate layers spots from the lightest colour at the back to the darkest at
// the front.
func (fg *FleckGenerator) Generate(ctx context.Context, cfg *config.Config, colors []color.RGBA) (image.Image, error) {
	pixelSize := cfg.AdjustBasePixelSize()
	order := lightToDark(colors)
	shares := tonalShares(cfg, order, 0.24, 0.14)

	c := newCanvas(cfg.Width, cfg.Height)
	for _, index := range slices.Backward(order[1:]) {
		target := int(shares[index] * float64(len(c.cells)))
		if err := fg.scatter(ctx, c, 1.4*float64(pixelSize), index, target); err != nil {
			return nil, err
		}
	}
	c.fill(order[0])

	img, err := c.render(ctx, colors, 1)
	if err != nil {
		return nil, err
	}
	if err := applyEffects(ctx, img, cfg, colors, pixelSize); err != nil {
		return nil, err
	}
	return img, nil
}

// spot is a candidate fleck. Spots with the highest score are stamped first.
type spot struct {
	x, y, radius, score float64
}

// scatter stamps spots of one colour until it covers target positions. Spots
// near the middle of a cluster score highest; the random part of the score
// leaves gaps inside clusters and strays outside them. A dominant colour can
// need more than one batch of spots.
func (fg *FleckGenerator) scatter(ctx context.Context, c *canvas, unit float64, colorIndex, target int) error {
	const spacing = 2.6 // base pixels between candidate spots
	clusters := newNoiseSource()
	pitch := spacing * unit
	pull := fg.guide.pull(colorIndex, int(float64(c.width)/unit), int(float64(c.height)/unit))
	columns := int(float64(c.width)/pitch) + 2
	rows := int(float64(c.height)/pitch) + 2

	const maxBatches = 12
	spots := make([]spot, 0, columns*rows)
	painted := 0
	for range maxBatches {
		spots = spots[:0]
		for row := range rows {
			if row%64 == 0 {
				if err := ctxErr(ctx); err != nil {
					return err
				}
			}
			for column := range columns {
				x := (float64(column) + rand.Float64()) * pitch
				y := (float64(row) + rand.Float64()) * pitch
				density := clusters.fractal(x/unit/28, y/unit/28, 2)
				spots = append(spots, spot{
					x: x, y: y,
					radius: unit * (1.1 + 2.1*rand.Float64()*rand.Float64()),
					score:  density + 1.3*noiseSpread*pull(x/unit, y/unit) + 0.32*rand.Float64(),
				})
			}
		}
		slices.SortFunc(spots, func(a, b spot) int { return cmp.Compare(b.score, a.score) })

		for _, s := range spots {
			if painted >= target {
				return nil
			}
			if err := ctxErr(ctx); err != nil {
				return err
			}
			painted += c.stamp(s, colorIndex)
		}
	}
	return nil
}

// stamp paints one slightly irregular round spot over the unpainted positions
// it touches and reports how many it claimed.
func (c *canvas) stamp(s spot, colorIndex int) int {
	stretch := 0.75 + 0.5*rand.Float64()
	sin, cos := math.Sincos(rand.Float64() * math.Pi)
	reach := s.radius * 1.34
	painted := 0
	for y := max(0, int(s.y-reach)); y <= min(c.height-1, int(s.y+reach)); y++ {
		for x := max(0, int(s.x-reach)); x <= min(c.width-1, int(s.x+reach)); x++ {
			dx, dy := float64(x)+0.5-s.x, float64(y)+0.5-s.y
			along, across := (dx*cos+dy*sin)*stretch, (dy*cos-dx*sin)/stretch
			if along*along+across*across > s.radius*s.radius {
				continue
			}
			if i := y*c.width + x; c.cells[i] == unpainted {
				c.cells[i] = int32(colorIndex)
				painted++
			}
		}
	}
	return painted
}
