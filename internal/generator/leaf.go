package generator

import (
	"context"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/bradsec/gocamo/internal/config"
)

// LeafGenerator creates layered foliage in the tradition of the ERDL leaf
// pattern: overlapping leaves with veins, dark twigs across them, and dark
// shadow in the gaps for depth.
type LeafGenerator struct {
	guide *photoGuide
}

// Generate works from the front of the foliage to the back, so nearer leaves
// hide the ones behind them.
func (lg *LeafGenerator) Generate(ctx context.Context, cfg *config.Config, colors []color.RGBA) (image.Image, error) {
	pixelSize := cfg.AdjustBasePixelSize()
	order := lightToDark(colors)
	shares := tonalShares(cfg, order, 0.16, 0.24)

	c := newCanvas(cfg.Width, cfg.Height)
	shadow := order[len(order)-1]
	const twigPart = 0.15 // part of the shadow colour drawn as twigs
	twigs, err := sampleField(ctx, c.width, c.height, pixelSize, zoom(1.2, twigTangle()))
	if err != nil {
		return nil, err
	}
	if err := c.paintLayer(ctx, twigs, shadow, shares[shadow]*twigPart); err != nil {
		return nil, err
	}
	if err := lg.scatter(ctx, c, 1.2*float64(pixelSize), order, shares); err != nil {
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

// scatter covers the canvas with leaves until only the shadow colour's share
// is left, then fills the gaps with shadow.
func (lg *LeafGenerator) scatter(ctx context.Context, c *canvas, unit float64, order []int, shares []float64) error {
	const (
		spacing   = 7.0 // base pixels between candidate leaves in one pass
		maxPasses = 12
	)
	shadow := order[len(order)-1]
	counts := make([]int, len(order))
	for _, cell := range c.cells {
		if cell != unpainted {
			counts[cell]++
		}
	}
	open := len(c.cells) - counts[shadow]
	shadowTarget := int(shares[shadow] * float64(len(c.cells)))

	clusters := make([]noiseSource, len(order))
	for i := range clusters {
		clusters[i] = newNoiseSource()
	}
	flow := newNoiseSource()
	pulls := make([]func(x, y float64) float64, len(order))
	for i, index := range order {
		pulls[i] = lg.guide.pull(index, int(float64(c.width)/unit), int(float64(c.height)/unit))
	}

	pitch := spacing * unit
	columns, rows := int(float64(c.width)/pitch)+2, int(float64(c.height)/pitch)+2
	for range maxPasses {
		for _, slot := range rand.Perm(columns * rows) {
			// One leaf can span the whole image at large base pixel sizes.
			if err := ctxErr(ctx); err != nil {
				return err
			}
			if open <= shadowTarget-counts[shadow] {
				c.fill(shadow)
				return nil
			}
			x := (float64(slot%columns) + rand.Float64() - 0.5) * pitch
			y := (float64(slot/columns) + rand.Float64() - 0.5) * pitch

			// Thin out leaves where the guide wants shadow.
			if rand.Float64() < min(0.95, 0.8*pulls[len(order)-1](x/unit, y/unit)) {
				continue
			}

			// Neighbouring leaves share a colour because the noise clusters
			// them. The deficit term steers coverage towards the target, and
			// its scaling keeps small shares from being crowded out.
			painted := float64(len(c.cells) - open + 1)
			tone, best := 0, math.Inf(-1)
			for i, index := range order[:len(order)-1] {
				deficit := shares[index] - float64(counts[index])/painted
				score := clusters[i].fractal(x/unit/34, y/unit/34, 2) + noiseSpread*pulls[i](x/unit, y/unit) + 8*deficit/math.Sqrt(shares[index])
				if score > best {
					tone, best = i, score
				}
			}

			l := newLeaf(x, y, unit, flow.fractal(x/unit/60, y/unit/60, 2)*2*math.Pi)
			// Veins must not push their colour past its share.
			vein := order[tone+1]
			l.plain = float64(counts[vein]) >= shares[vein]*float64(len(c.cells))
			claimed, veins := c.stampLeaf(l, order[tone], vein)
			counts[order[tone]] += claimed
			counts[vein] += veins
			open -= claimed + veins

			// Slivers of mostly hidden leaves would only add shadow clutter.
			if float64(claimed) > 0.4*l.length*l.width && counts[shadow] < shadowTarget {
				l.x += 0.7 * unit
				l.y += 1.0 * unit
				l.plain = true
				cast, _ := c.stampLeaf(l, shadow, shadow)
				counts[shadow] += cast
				open -= cast
			}
		}
	}

	// Leftover gaps go to whichever colour is furthest below its target.
	short := slices.MaxFunc(order, func(a, b int) int {
		deficit := func(i int) int { return int(shares[i]*float64(len(c.cells))) - counts[i] }
		return deficit(a) - deficit(b)
	})
	c.fill(short)
	return nil
}

// twigTangle shapes long thin twigs. Its gate is weaker than branchField's, so
// strokes stay narrow instead of swelling into patches.
func twigTangle() func(x, y float64) float64 {
	ridge, gate, warpX, warpY := newNoiseSource(), newNoiseSource(), newNoiseSource(), newNoiseSource()
	return func(x, y float64) float64 {
		wx := x + 9*warpX.fractal(x/22, y/22, 2)
		wy := y + 9*warpY.fractal(x/22, y/22, 2)
		return 0.5*gate.fractal(x/45, y/45, 2) - 3*math.Abs(ridge.at(wx/38, wy/38))
	}
}

// leaf is one leaf outline. Lengths are in canvas positions.
type leaf struct {
	x, y          float64 // centre
	sin, cos      float64
	length, width float64 // width is the half-width at the broadest point
	bend          float64
	lobes         float64 // 0 gives a smooth leaf, otherwise an oak-like outline
	phase         float64
	unit          float64
	plain         bool // no veins, used for shadows
}

func newLeaf(x, y, unit, direction float64) leaf {
	size := 9 + 13*rand.Float64()
	l := leaf{
		x: x, y: y,
		length: size * unit,
		width:  size * unit * (0.15 + 0.09*rand.Float64()),
		bend:   (rand.Float64() - 0.5) * 0.5,
		phase:  rand.Float64() * 2 * math.Pi,
		unit:   unit,
	}
	if rand.Float64() < 0.4 {
		l.lobes = 3 + float64(rand.IntN(2))
		l.width *= 1.45
	}
	l.sin, l.cos = math.Sincos(direction + (rand.Float64()-0.5)*1.9)
	return l
}

// locate reports whether an offset from the leaf's centre is on the leaf, and
// whether it is on a vein.
func (l *leaf) locate(dx, dy float64) (inside, vein bool) {
	along := (dx*l.cos+dy*l.sin)/l.length + 0.5
	if along < -0.16 || along > 1 {
		return false, false
	}
	across := dy*l.cos - dx*l.sin - l.bend*l.length*(along-0.5)*(along-0.5)
	side := math.Abs(across)
	if along < 0 {
		return side < 0.32*l.unit, false
	}

	// Even the widest lobe reaches only 1.1 widths.
	if side > 1.1*l.width {
		return false, false
	}

	// Two square roots give along^(3/4) without a general power per pixel.
	half := l.width * math.Sin(math.Pi*math.Sqrt(along*math.Sqrt(along)))
	if l.lobes > 0 {
		half *= 0.78 + 0.32*math.Cos(2*math.Pi*l.lobes*along+math.Pi)
	} else {
		half *= 1 + 0.07*math.Sin(9*along+l.phase)
	}
	if side > half {
		return false, false
	}
	if l.plain {
		return true, false
	}

	if side < 0.26*l.unit*(1.3-along) {
		return true, true
	}
	// Side veins branch forward from the midrib and stop short of the edge.
	const veinSpacing = 0.17
	position := math.Mod(along-0.8*side/l.length+1, veinSpacing) * l.length
	return true, side < 0.72*half && along > 0.1 && position < 0.3*l.unit
}

// stampLeaf paints the unpainted positions under a leaf and reports how many
// went to the blade and how many to the veins.
func (c *canvas) stampLeaf(l leaf, blade, veinColor int) (claimed, veins int) {
	// The stem reaches 0.66 lengths from the centre, and the widest lobe plus
	// the bend reaches 1.1 widths and 0.11 lengths to the side.
	along, across := 0.66*l.length+1, 1.1*l.width+0.11*l.length+1
	sin, cos := math.Abs(l.sin), math.Abs(l.cos)
	reachX, reachY := along*cos+across*sin, along*sin+across*cos
	for y := max(0, int(l.y-reachY)); y <= min(c.height-1, int(l.y+reachY)); y++ {
		for x := max(0, int(l.x-reachX)); x <= min(c.width-1, int(l.x+reachX)); x++ {
			i := y*c.width + x
			if c.cells[i] != unpainted {
				continue
			}
			inside, vein := l.locate(float64(x)+0.5-l.x, float64(y)+0.5-l.y)
			switch {
			case vein:
				c.cells[i] = int32(veinColor)
				veins++
			case inside:
				c.cells[i] = int32(blade)
				claimed++
			}
		}
	}
	return claimed, veins
}
