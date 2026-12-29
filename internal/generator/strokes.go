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

// A mark is bounded in brush coordinates, measured in base pixels.
type brushMark struct {
	halfLength, halfWidth, angle float64
	contains                     func(x, y float64) bool
}

func paintStrokes(ctx context.Context, cfg *config.Config, colors []color.RGBA, guide *photoGuide, light, dark float64, makeMark func(bool) brushMark) (image.Image, error) {
	unit := cfg.AdjustBasePixelSize()
	scale := float64(unit)
	order := lightToDark(colors)
	shares := tonalShares(cfg, order, light, dark)
	c := newCanvas(cfg.Width, cfg.Height)
	var pixels []int
	for depth, index := range slices.Backward(order[1:]) {
		pull := guide.pull(index, c.width/unit, c.height/unit)
		left := int(float64(len(c.cells)) * shares[index])
		for left > 0 {
			if err := ctxErr(ctx); err != nil {
				return nil, err
			}
			cx, cy := rand.IntN(c.width), rand.IntN(c.height)
			if guide != nil {
				best := math.Inf(-1)
				for range 12 {
					x, y := rand.IntN(c.width), rand.IntN(c.height)
					if c.cells[y*c.width+x] != unpainted {
						continue
					}
					score := rand.Float64() + pull(float64(x)/scale, float64(y)/scale)
					if score > best {
						cx, cy, best = x, y, score
					}
				}
			}
			mark := makeMark(depth == len(order)-2)
			// Shrink the last marks so a coverage limit rarely slices across a stroke.
			strokeScale := min(0.75*scale, max(.15, math.Sqrt(float64(left)/(mark.halfLength*mark.halfWidth))))
			if guide != nil {
				// Keep long strokes local to their chosen region of the photo.
				strokeScale = min(strokeScale, max(1, float64(min(c.width, c.height))/(4*mark.halfLength)))
			}
			sin, cos := math.Sincos(mark.angle)
			dx := int(strokeScale * (math.Abs(cos)*mark.halfLength + math.Abs(sin)*mark.halfWidth))
			dy := int(strokeScale * (math.Abs(sin)*mark.halfLength + math.Abs(cos)*mark.halfWidth))
			pixels = pixels[:0]
			for y := max(0, cy-dy); y <= min(c.height-1, cy+dy); y++ {
				if y%64 == 0 {
					if err := ctxErr(ctx); err != nil {
						return nil, err
					}
				}
				row := c.cells[y*c.width : (y+1)*c.width]
				for x := max(0, cx-dx); x <= min(c.width-1, cx+dx); x++ {
					if row[x] != unpainted {
						continue
					}
					u, v := float64(x-cx)/strokeScale, float64(y-cy)/strokeScale
					if mark.contains(u*cos+v*sin, v*cos-u*sin) {
						pixels = append(pixels, y*c.width+x)
					}
				}
			}
			pixels = pixels[:min(len(pixels), left)]
			for _, i := range pixels {
				c.cells[i] = int32(index)
			}
			left -= len(pixels)
		}
	}
	c.fill(order[0])
	return finishPattern(ctx, c, cfg, colors, 1)
}
