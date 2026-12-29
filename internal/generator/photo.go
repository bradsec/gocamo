package generator

import (
	"cmp"
	"context"
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/bradsec/gocamo/internal/config"
)

// thumbnailSide is the longest side of the reduced photo used for analysis.
const thumbnailSide = 192

// averageThumbnail crops the photo to the output's aspect ratio and reduces it
// by averaging, so every part of the photo counts towards the palette.
func averageThumbnail(img image.Image, targetWidth, targetHeight int) *image.RGBA {
	crop := cropToAspect(img.Bounds(), targetWidth, targetHeight)
	longest := max(targetWidth, targetHeight)
	width := max(1, thumbnailSide*targetWidth/longest)
	height := max(1, thumbnailSide*targetHeight/longest)

	thumbnail := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		top := y * crop.Dy() / height
		bottom := max(top+1, (y+1)*crop.Dy()/height)
		for x := range width {
			left := x * crop.Dx() / width
			right := max(left+1, (x+1)*crop.Dx()/width)
			thumbnail.SetRGBA(x, y, averageColor(img, image.Rect(left, top, right, bottom).Add(crop.Min)))
		}
	}
	return thumbnail
}

// averageColor returns the opaque mean color of a non-empty area. It averages
// in linear light, the way fine detail blends when seen from a distance.
func averageColor(img image.Image, area image.Rectangle) color.RGBA {
	var red, green, blue float64
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			red += linearChannel[r>>8]
			green += linearChannel[g>>8]
			blue += linearChannel[b>>8]
		}
	}
	count := float64(area.Dx() * area.Dy())
	return color.RGBA{R: encodeChannel(red / count), G: encodeChannel(green / count), B: encodeChannel(blue / count), A: 255}
}

// extractColors returns k main colors of the thumbnail. The same thumbnail
// always gives the same colors.
func extractColors(ctx context.Context, thumbnail *image.RGBA, k int) ([]color.RGBA, error) {
	bounds := thumbnail.Bounds()
	pixels := make([]color.Color, 0, bounds.Dx()*bounds.Dy())
	for y := range bounds.Dy() {
		for x := range bounds.Dx() {
			pixels = append(pixels, thumbnail.RGBAAt(x, y))
		}
	}
	return kMeansClustering(ctx, pixels, k, 100)
}

// generateStyled draws the photo's colors with one of the palette generators.
// Unless ratios were given, each color covers as much of the pattern as it
// does of the photo.
func generateStyled(ctx context.Context, cfg *config.Config, thumbnail *image.RGBA, mainColors []color.RGBA) (image.Image, error) {
	palette, shares := measureShares(thumbnail, mainColors)
	if len(palette) < 2 {
		return nil, fmt.Errorf("the photo has only one distinct color, a styled pattern needs at least 2")
	}

	localCfg := *cfg
	if cfg.RatiosString == "" {
		// Any non-empty value stops generators from applying their own balance.
		localCfg.RatiosString = "photo"
		localCfg.ColorRatios = shares
	} else if err := localCfg.SetColorRatios(len(palette)); err != nil {
		return nil, fmt.Errorf("error setting color ratios: %w", err)
	}

	var guide *photoGuide
	if cfg.Guided {
		guide = newPhotoGuide(thumbnail, palette)
	}
	gen, err := newGenerator(cfg.Style, guide)
	if err != nil {
		return nil, err
	}
	return gen.Generate(ctx, &localCfg, palette)
}

// measureShares returns the distinct colors that occur in the thumbnail, most
// common first, and the fraction of pixels closest to each.
func measureShares(thumbnail *image.RGBA, colors []color.RGBA) ([]color.RGBA, []float64) {
	labs := make([][3]float64, len(colors))
	for i, c := range colors {
		labs[i] = toOKLab(c)
	}
	counts := make(map[color.RGBA]int, len(colors))
	bounds := thumbnail.Bounds()
	for y := range bounds.Dy() {
		for x := range bounds.Dx() {
			pixel := toOKLab(thumbnail.RGBAAt(x, y))
			closest, best := 0, math.Inf(1)
			for i, lab := range labs {
				if d := distance(pixel, lab); d < best {
					closest, best = i, d
				}
			}
			counts[colors[closest]]++
		}
	}

	palette := make([]color.RGBA, 0, len(counts))
	for _, c := range colors {
		if counts[c] > 0 && !slices.Contains(palette, c) {
			palette = append(palette, c)
		}
	}
	slices.SortStableFunc(palette, func(a, b color.RGBA) int { return cmp.Compare(counts[b], counts[a]) })
	shares := make([]float64, len(palette))
	for i, c := range palette {
		shares[i] = float64(counts[c]) / float64(bounds.Dx()*bounds.Dy())
	}
	return palette, shares
}

const (
	// noiseSpread is roughly the standard deviation of fractal noise. It
	// brings a guide's pull to the same scale as the pattern's own noise.
	noiseSpread = 0.2
	// guideStrength is the photo's influence relative to the pattern's own
	// noise. Much higher values make the scene recognisable.
	guideStrength = 0.9
	// guideBlur is the blur radius relative to the thumbnail's shorter side.
	guideBlur = 0.05
)

// photoGuide records where in the photo each palette color belongs. A nil
// guide has no influence.
type photoGuide struct {
	width, height int
	// affinity holds one blurred map per color with mean 0 and deviation 1.
	affinity [][]float64
}

func newPhotoGuide(thumbnail *image.RGBA, palette []color.RGBA) *photoGuide {
	bounds := thumbnail.Bounds()
	g := &photoGuide{width: bounds.Dx(), height: bounds.Dy(), affinity: make([][]float64, len(palette))}
	labs := make([][3]float64, len(palette))
	for i, c := range palette {
		labs[i] = toOKLab(c)
		g.affinity[i] = make([]float64, g.width*g.height)
	}

	// Soft membership: a pixel between two colors counts partly towards both.
	const softness = 0.06 // OKLab distance
	weights := make([]float64, len(palette))
	for p := range g.width * g.height {
		pixel := toOKLab(thumbnail.RGBAAt(p%g.width, p/g.width))
		nearest := math.Inf(1)
		for i, lab := range labs {
			weights[i] = distance(pixel, lab)
			nearest = min(nearest, weights[i])
		}
		total := 0.0
		for i, d := range weights {
			// Relative to the nearest color, so the total never reaches zero.
			weights[i] = math.Exp((nearest*nearest - d*d) / (2 * softness * softness))
			total += weights[i]
		}
		for i, w := range weights {
			g.affinity[i][p] = w / total
		}
	}

	radius := int(math.Ceil(guideBlur * float64(min(g.width, g.height))))
	for _, m := range g.affinity {
		// Three box blurs approximate a Gaussian.
		for range 3 {
			boxBlur(m, g.width, g.height, radius)
		}
		standardise(m)
	}
	return g
}

// boxBlur averages each value with its neighbours, first along rows and then
// along columns. Edge values repeat beyond the border.
func boxBlur(values []float64, width, height, radius int) {
	line := make([]float64, max(width, height))
	blur := func(start, stride, length int) {
		for i := range length {
			line[i] = values[start+i*stride]
		}
		at := func(i int) float64 { return line[min(length-1, max(0, i))] }
		sum := 0.0
		for i := -radius; i <= radius; i++ {
			sum += at(i)
		}
		for i := range length {
			values[start+i*stride] = sum / float64(2*radius+1)
			sum += at(i+radius+1) - at(i-radius)
		}
	}
	for y := range height {
		blur(y*width, 1, width)
	}
	for x := range width {
		blur(x, width, height)
	}
}

// standardise shifts and scales values to mean 0 and deviation 1. A map with
// no real variation becomes all zeros.
func standardise(values []float64) {
	mean, squares := 0.0, 0.0
	for _, v := range values {
		mean += v / float64(len(values))
	}
	for _, v := range values {
		squares += (v - mean) * (v - mean)
	}
	deviation := math.Sqrt(squares / float64(len(values)))
	for i, v := range values {
		if deviation < 1e-6 {
			values[i] = 0
		} else {
			values[i] = (v - mean) / deviation
		}
	}
}

// pull returns the guide's preference for a color at each point of a pattern
// that is columns x rows base pixels in size.
func (g *photoGuide) pull(colorIndex, columns, rows int) func(x, y float64) float64 {
	if g == nil {
		return func(_, _ float64) float64 { return 0 }
	}
	m := g.affinity[colorIndex]
	return func(x, y float64) float64 {
		return guideStrength * g.at(m, x/float64(max(1, columns)), y/float64(max(1, rows)))
	}
}

// steer adds the guide's pull to a layer's field, scaled to the field's own
// variation so every pattern is influenced equally.
func (g *photoGuide) steer(colorIndex, columns, rows int, field func(x, y float64) float64) func(x, y float64) float64 {
	if g == nil {
		return field
	}
	const side = 24
	sum, squares := 0.0, 0.0
	for i := range side * side {
		// Uneven steps avoid sampling only the noise's lattice points.
		v := field(float64(i%side)*7.37, float64(i/side)*7.37)
		sum += v
		squares += v * v
	}
	mean := sum / (side * side)
	spread := math.Sqrt(max(0, squares/(side*side)-mean*mean))
	pull := g.pull(colorIndex, columns, rows)
	return func(x, y float64) float64 {
		return field(x, y) + spread*pull(x, y)
	}
}

// at interpolates a map at a position given as fractions of its size.
func (g *photoGuide) at(m []float64, u, v float64) float64 {
	x := min(float64(g.width-1), max(0, u*float64(g.width)-0.5))
	y := min(float64(g.height-1), max(0, v*float64(g.height)-0.5))
	x0, y0 := int(x), int(y)
	x1, y1 := min(x0+1, g.width-1), min(y0+1, g.height-1)
	top := lerp(m[y0*g.width+x0], m[y0*g.width+x1], x-float64(x0))
	bottom := lerp(m[y1*g.width+x0], m[y1*g.width+x1], x-float64(x0))
	return lerp(top, bottom, y-float64(y0))
}

// toOKLab converts a color to OKLab, where distance matches perceived
// difference. See https://bottosson.github.io/posts/oklab/.
func toOKLab(c color.RGBA) [3]float64 {
	r, g, b := linearChannel[c.R], linearChannel[c.G], linearChannel[c.B]
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	return [3]float64{
		0.2104542553*l + 0.7936177850*m - 0.0040720468*s,
		1.9779984951*l - 2.4285922050*m + 0.4505937099*s,
		0.0259040371*l + 0.7827717662*m - 0.8086757660*s,
	}
}

func fromOKLab(c [3]float64) color.RGBA {
	l := c[0] + 0.3963377774*c[1] + 0.2158037573*c[2]
	m := c[0] - 0.1055613458*c[1] - 0.0638541728*c[2]
	s := c[0] - 0.0894841775*c[1] - 1.2914855480*c[2]
	l, m, s = l*l*l, m*m*m, s*s*s
	return color.RGBA{
		R: encodeChannel(4.0767416621*l - 3.3077115913*m + 0.2309699292*s),
		G: encodeChannel(-1.2684380046*l + 2.6097574011*m - 0.3413193965*s),
		B: encodeChannel(-0.0041960863*l - 0.7034186147*m + 1.7076147010*s),
		A: 255,
	}
}

// linearChannel maps 8-bit sRGB values to linear light.
var linearChannel = func() (table [256]float64) {
	for i := range table {
		v := float64(i) / 255
		if v <= 0.04045 {
			table[i] = v / 12.92
		} else {
			table[i] = math.Pow((v+0.055)/1.055, 2.4)
		}
	}
	return table
}()

func encodeChannel(v float64) uint8 {
	if v <= 0.0031308 {
		v *= 12.92
	} else {
		v = 1.055*math.Pow(v, 1/2.4) - 0.055
	}
	return uint8(math.Round(255 * min(1, max(0, v))))
}
