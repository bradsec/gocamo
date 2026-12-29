package generator

import (
	"context"
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/bradsec/gocamo/internal/config"
)

// M90Generator creates large, flat Swedish M90 polygons.
type M90Generator struct{ guide *photoGuide }

// Generate cuts each tone along the facets of a rotated triangular mesh.
func (g *M90Generator) Generate(ctx context.Context, cfg *config.Config, colors []color.RGBA) (image.Image, error) {
	b := cfg.AdjustBasePixelSize()
	order := lightToDark(colors)
	shares := tonalShares(cfg, order, 0.18, 0.16)
	c := newCanvas(cfg.Width, cfg.Height)
	layers := make([]layer, 0, len(order))

	for _, index := range slices.Backward(order) {
		n := newNoiseSource()
		sin, cos := math.Sincos(n.value(5, 6) * math.Pi)
		size := float64(b) * 16
		// Keep enough facets in each photo region for the guide to steer.
		if g.guide != nil {
			size = min(size, max(1, float64(min(c.width, c.height))/9))
		}
		pull := g.guide.pull(index, c.width, c.height)
		field := func(x, y float64) float64 {
			return facet(n, (x*cos+y*sin)/(1.15*size)+4.2, (y*cos-x*sin)/(.8*size)+1.3) + .2*pull(x, y)
		}
		layers = append(layers, layer{index, shares[index], field})
	}

	if err := c.paint(ctx, 1, layers); err != nil {
		return nil, err
	}
	return finishPattern(ctx, c, cfg, colors, 1)
}

// Linear interpolation on triangles keeps every contour segment straight.
func facet(n noiseSource, x, y float64) float64 {
	i, j := int64(math.Floor(x)), int64(math.Floor(y))
	u, v := x-float64(i), y-float64(j)
	if u+v < 1 {
		return (1-u-v)*n.value(i, j) + u*n.value(i+1, j) + v*n.value(i, j+1)
	}
	return (u+v-1)*n.value(i+1, j+1) + (1-v)*n.value(i+1, j) + (1-u)*n.value(i, j+1)
}
