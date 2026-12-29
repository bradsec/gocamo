package generator

import (
	"context"
	"math"
	"math/rand/v2"

	"github.com/bradsec/gocamo/internal/config"
)

// spotPainter tracks the remaining area of each colour, including nested marks.
type spotPainter struct {
	*canvas
	unit float64
	left []int
	pull []func(float64, float64) float64
}

func newSpotPainter(cfg *config.Config, guide *photoGuide, shares []float64) *spotPainter {
	b := cfg.AdjustBasePixelSize()
	p := &spotPainter{canvas: newCanvas(cfg.Width, cfg.Height), unit: float64(b)}
	for i, f := range shares {
		p.left = append(p.left, int(f*float64(len(p.cells))))
		if guide != nil {
			p.pull = append(p.pull, guide.pull(i, cfg.Width/b, cfg.Height/b))
		}
	}
	return p
}

func (p *spotPainter) centre(i int) (float64, float64) {
	x, y := rand.IntN(p.width), rand.IntN(p.height)
	best := math.Inf(-1)
	for range 6 {
		u, v := rand.IntN(p.width), rand.IntN(p.height)
		if p.cells[v*p.width+u] != unpainted {
			continue
		}
		if p.pull == nil {
			return float64(u), float64(v)
		}
		score := p.pull[i](float64(u)/p.unit, float64(v)/p.unit) + rand.Float64()
		if score > best {
			x, y, best = u, v, score
		}
	}
	return float64(x), float64(y)
}

// shape stamps an ellipse while the colour has budget left. Small
// shapes are always finished, which can overshoot the budget slightly. Shapes
// large enough to upset the colour shares are cut off at the budget instead.
func (p *spotPainter) shape(ctx context.Context, i int, x, y, a, b, angle float64) {
	if p.left[i] <= 0 {
		return
	}
	clip := math.Pi*a*b > 0.01*float64(len(p.cells))
	s, c := math.Sincos(angle)
	r := max(a, b)
	for v := max(0, int(y-r)); v <= min(p.height-1, int(y+r)); v++ {
		if ctx.Err() != nil {
			return
		}
		for u := max(0, int(x-r)); u <= min(p.width-1, int(x+r)); u++ {
			j := v*p.width + u
			if p.cells[j] != unpainted {
				continue
			}
			dx, dy := float64(u)-x, float64(v)-y
			m, n := (dx*c+dy*s)/a, (dy*c-dx*s)/b
			if m*m+n*n <= 1 {
				p.cells[j] = int32(i)
				p.left[i]--
				if clip && p.left[i] <= 0 {
					return
				}
			}
		}
	}
}
