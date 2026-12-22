package generator

import (
	"context"
	"image"
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/bradsec/gocamo/pkg/config"
)

// applyEffects adds the optional texture effects. Noise and edge detail belong
// to the print itself, so the material effects go on top of them.
func applyEffects(ctx context.Context, img *image.NRGBA, cfg *config.Config, colors []color.RGBA, pixelSize int) error {
	if cfg.AddNoise {
		addNoiseNRGBA(img, colors)
	}
	if cfg.AddEdge {
		addEdgeDetailsNRGBA(img, pixelSize)
	}
	return applyMaterialEffects(ctx, img.Pix, img.Rect.Dx(), img.Rect.Dy(), cfg, colors, pixelSize)
}

// applyMaterialEffects draws the -effect options on the pixels of an opaque
// RGBA or NRGBA image, which share one layout when nothing is transparent.
func applyMaterialEffects(ctx context.Context, pix []uint8, width, height int, cfg *config.Config, colors []color.RGBA, pixelSize int) error {
	effects, err := cfg.EffectList()
	if err != nil {
		return err
	}
	s := &surface{
		pix: pix, width: width, height: height, step: pixelSize, unit: float64(pixelSize),
		strength: map[string]float64{"light": 0.55, "heavy": 1.6}[cfg.EffectLevel],
		pale:     palest(colors),
	}
	if s.strength == 0 {
		s.strength = 1
	}
	for _, effect := range effects {
		switch effect {
		case "fabric":
			err = s.fabric(ctx)
		case "worn":
			err = s.worn(ctx)
		case "scratch":
			err = s.scratch(ctx)
		case "dirt":
			err = s.dirt(ctx)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// surface is the image a material effect works on. Sizes are in units of the
// base pixel size so effects keep their proportion to the pattern.
type surface struct {
	pix           []uint8
	width, height int
	step          int
	unit          float64
	strength      float64
	pale          [3]float64 // what shows where the color has rubbed off
}

// palest returns the lightest palette color faded towards bare, light cloth.
func palest(colors []color.RGBA) [3]float64 {
	c := colors[lightToDark(colors)[0]]
	const bare = 214
	return [3]float64{lerp(float64(c.R), bare, 0.45), lerp(float64(c.G), bare, 0.45), lerp(float64(c.B), bare-10, 0.45)}
}

// eachPixel calls edit for every pixel, checking for cancellation as it goes.
func (s *surface) eachPixel(ctx context.Context, edit func(x, y int, p []uint8)) error {
	for y := range s.height {
		if y%64 == 0 {
			if err := ctxErr(ctx); err != nil {
				return err
			}
		}
		row := s.pix[y*s.width*4 : (y+1)*s.width*4]
		for x := range s.width {
			edit(x, y, row[x*4:x*4+4])
		}
	}
	return ctxErr(ctx)
}

func blendTo(p []uint8, target [3]float64, amount float64) {
	amount = min(1, max(0, amount))
	for i, t := range target {
		p[i] = uint8(lerp(float64(p[i]), t, amount) + 0.5)
	}
}

func scale(p []uint8, factor float64) {
	for i := range 3 {
		p[i] = uint8(min(255, max(0, float64(p[i])*factor)) + 0.5)
	}
}

// ramp rises smoothly from 0 at low to 1 at high.
func ramp(low, high, v float64) float64 {
	return fade(min(1, max(0, (v-low)/(high-low))))
}

// fabric shades a plain weave with uneven threads and a ripstop grid.
func (s *surface) fabric(ctx context.Context) error {
	const ripstopThreads = 26
	thread := max(2, int(math.Round(s.unit*0.75)))
	tone := newNoiseSource()

	// The highlight across one thread, brightest in the middle.
	profile := make([]float64, thread)
	for i := range profile {
		profile[i] = math.Sin(math.Pi*(float64(i)+0.5)/float64(thread)) - 0.64
	}
	return s.eachPixel(ctx, func(x, y int, p []uint8) {
		column, row := x/thread, y/thread
		shade := 0.0
		if (column+row)%2 == 0 {
			shade = 0.13*profile[x%thread] + 0.07*(tone.value(int64(column), -1)-0.5) + 0.02
		} else {
			shade = 0.13*profile[y%thread] + 0.07*(tone.value(-1, int64(row))-0.5) - 0.02
		}
		if column%ripstopThreads == 0 || row%ripstopThreads == 0 {
			shade += 0.10
		} else if column%ripstopThreads == 1 || row%ripstopThreads == 1 {
			shade -= 0.09 // the raised thread's shadow
		}
		// Multiplying alone leaves dark colors looking flat.
		scale(p, 1+s.strength*shade)
		lift := s.strength * max(0, shade) * 40
		for i := range 3 {
			p[i] = uint8(min(255, float64(p[i])+lift))
		}
	})
}

// worn fades broad areas and rubs the most faded ones through to the base.
func (s *surface) worn(ctx context.Context) error {
	broad, rub, detail, grain := newNoiseSource(), newNoiseSource(), newNoiseSource(), newNoiseSource()
	fading, err := sampleField(ctx, s.width, s.height, s.step, func(x, y float64) float64 {
		return broad.fractal(x/62, y/48, 3)
	})
	if err != nil {
		return err
	}
	rubbing, err := sampleField(ctx, s.width, s.height, s.step, func(x, y float64) float64 {
		return rub.fractal(x/17, y/12, 4) + 0.35*detail.at(x/2.3, y/2.3)
	})
	if err != nil {
		return err
	}

	speck := max(1, s.step/3)
	limit := 0.40 - 0.14*s.strength
	return s.eachPixel(ctx, func(x, y int, p []uint8) {
		f := float64(fading.at(x, y))
		faded := ramp(-0.35, 0.40, f)
		gray := 0.30*float64(p[0]) + 0.59*float64(p[1]) + 0.11*float64(p[2])
		bleached := [3]float64{}
		for i := range bleached {
			// Lose saturation first, then lighten.
			bleached[i] = lerp(lerp(float64(p[i]), gray, 0.35), s.pale[i], 0.45)
		}
		blendTo(p, bleached, s.strength*(0.15+0.60*faded))

		// Grain breaks the rubbed edges into threads and flecks.
		speckle := grain.value(int64(x/speck), int64(y/speck)) - 0.5
		rubbed := ramp(limit, limit+0.10, float64(rubbing.at(x, y))+0.55*f+0.26*speckle)
		blendTo(p, s.pale, 0.78*rubbed)
	})
}

// mask holds how strongly an effect's marks cover each pixel, 0 to 255.
type mask []uint8

// dot raises the mask under a soft-edged disc. Overlapping dots do not add up,
// so a stroke made of dots has even strength.
func (s *surface) dot(m mask, x, y, radius, alpha float64) {
	reach := radius + 0.5
	for py := max(0, int(y-reach)); py <= min(s.height-1, int(y+reach)); py++ {
		for px := max(0, int(x-reach)); px <= min(s.width-1, int(x+reach)); px++ {
			cover := min(1, reach-math.Hypot(float64(px)+0.5-x, float64(py)+0.5-y))
			if cover <= 0 {
				continue
			}
			i := py*s.width + px
			m[i] = max(m[i], uint8(255*alpha*cover))
		}
	}
}

// stroke is one scratch. Lengths are in pixels.
type stroke struct {
	x, y, angle, length, radius float64
	alpha, bend                 float64
}

func (s *surface) drawStroke(m mask, l stroke, skips noiseSource) {
	pace := max(0.5, l.radius*0.6)
	x, y, angle := l.x, l.y, l.angle
	for d := 0.0; d < l.length; d += pace {
		at := d / l.length
		taper := math.Sqrt(math.Sin(math.Pi * min(1, at+0.02)))
		// A scratch skips where it lost contact.
		contact := ramp(-0.45, 0.05, skips.at(d/(9*s.unit), l.x+l.y))
		s.dot(m, x, y, l.radius*(0.5+0.5*taper), l.alpha*taper*contact)
		angle += l.bend * pace / l.length
		x += math.Cos(angle) * pace
		y += math.Sin(angle) * pace
	}
}

// scratch adds long scratches that mostly share a direction, a few deep ones
// with a shadow, and patches of fine scuffs.
func (s *surface) scratch(ctx context.Context) error {
	light, shadow := make(mask, s.width*s.height), make(mask, s.width*s.height)
	skips := newNoiseSource()
	grainAngle := rand.Float64() * math.Pi
	area := float64(s.width) * float64(s.height) / (s.unit * s.unit)
	point := func() (float64, float64) {
		return rand.Float64() * float64(s.width), rand.Float64() * float64(s.height)
	}

	for range int(math.Ceil(area / 400 * s.strength)) {
		if err := ctxErr(ctx); err != nil {
			return err
		}
		l := stroke{angle: grainAngle + rand.NormFloat64()*0.22, bend: rand.NormFloat64() * 0.16}
		l.x, l.y = point()
		if rand.Float64() < 0.2 {
			l.angle = rand.Float64() * 2 * math.Pi
		}
		l.length = s.unit * (7 + 75*math.Pow(rand.Float64(), 2.5))
		l.radius = s.unit * (0.09 + 0.10*rand.Float64())
		l.alpha = 0.5 + 0.45*rand.Float64()
		if rand.Float64() < 0.18 {
			l.radius = s.unit * (0.20 + 0.16*rand.Float64())
			l.alpha = 0.95
			cast := l
			cast.x += 0.28 * s.unit
			cast.y += 0.32 * s.unit
			cast.alpha = 0.6
			s.drawStroke(shadow, cast, skips)
		}
		s.drawStroke(light, l, skips)
	}

	for range int(math.Ceil(area / 4500 * s.strength)) {
		if err := ctxErr(ctx); err != nil {
			return err
		}
		x, y := point()
		angle := grainAngle + rand.NormFloat64()*0.5
		spread := s.unit * (3 + 6*rand.Float64())
		for range 14 + rand.IntN(26) {
			s.drawStroke(light, stroke{
				x: x + rand.NormFloat64()*spread, y: y + rand.NormFloat64()*spread*0.6,
				angle:  angle + rand.NormFloat64()*0.08,
				length: s.unit * (3 + 9*rand.Float64()), radius: 0.07 * s.unit,
				alpha: 0.3 + 0.4*rand.Float64(),
			}, skips)
		}
	}

	return s.eachPixel(ctx, func(x, y int, p []uint8) {
		i := y*s.width + x
		if shadow[i] > 0 {
			scale(p, 1-0.55*float64(shadow[i])/255)
		}
		if light[i] > 0 {
			// Pale scratches vanish on pale colors, so those get dark ones.
			target := s.pale
			if float64(p[0])+float64(p[1])+float64(p[2]) > 0.85*(s.pale[0]+s.pale[1]+s.pale[2]) {
				target = [3]float64{s.pale[0] * 0.6, s.pale[1] * 0.6, s.pale[2] * 0.6}
			}
			blendTo(p, target, 0.85*float64(light[i])/255)
		}
	})
}

// dirt adds a film of dust and clusters of mud splatter, both heavier towards
// the bottom of the image.
func (s *surface) dirt(ctx context.Context) error {
	mudColor, dustColor := [3]float64{78, 60, 41}, [3]float64{152, 132, 101}
	mud := make(mask, s.width*s.height)
	area := float64(s.width) * float64(s.height) / (s.unit * s.unit)
	for range int(math.Ceil(area / 1500 * s.strength)) {
		if err := ctxErr(ctx); err != nil {
			return err
		}
		x := rand.Float64() * float64(s.width)
		y := math.Pow(rand.Float64(), 0.55) * float64(s.height)
		s.splat(mud, x, y, s.unit*(0.9+4.2*math.Pow(rand.Float64(), 2)))
	}

	film, grain, texture := newNoiseSource(), newNoiseSource(), newNoiseSource()
	dust, err := sampleField(ctx, s.width, s.height, s.step, func(x, y float64) float64 {
		return film.fractal(x/38, y/26, 4)
	})
	if err != nil {
		return err
	}
	speck := max(1, s.step/3)
	return s.eachPixel(ctx, func(x, y int, p []uint8) {
		low := float64(y) / float64(s.height)
		speckle := grain.value(int64(x/speck), int64(y/speck))
		film := ramp(-0.35, 0.45, float64(dust.at(x, y))+0.35*(low-0.5))
		blendTo(p, dustColor, s.strength*film*(0.22+0.30*speckle*low))
		if m := mud[y*s.width+x]; m > 0 {
			blendTo(p, mudColor, 0.9*float64(m)/255)
			scale(p, 0.92+0.16*texture.value(int64(x/speck), int64(y/speck)))
		}
	})
}

// splat stamps a lobed blot with droplets thrown outwards from it.
func (s *surface) splat(m mask, x, y, radius float64) {
	outline := newNoiseSource()
	reach := radius * 1.5
	for py := max(0, int(y-reach)); py <= min(s.height-1, int(y+reach)); py++ {
		for px := max(0, int(x-reach)); px <= min(s.width-1, int(x+reach)); px++ {
			dx, dy := float64(px)+0.5-x, float64(py)+0.5-y
			d := math.Hypot(dx, dy)
			// Reading noise on a circle keeps the outline seamless.
			nx, ny := 0.0, 0.0
			if d > 0 {
				nx, ny = dx/d, dy/d
			}
			edge := radius * (1 + 0.5*outline.fractal(nx*2.2+5, ny*2.2+5, 2))
			if cover := min(1, edge-d+0.5); cover > 0 {
				i := py*s.width + px
				m[i] = max(m[i], uint8(235*cover))
			}
		}
	}

	heading := rand.Float64() * 2 * math.Pi
	for range 10 + rand.IntN(26) {
		angle := heading + rand.NormFloat64()*1.1
		distance := radius*1.1 + s.unit*math.Abs(rand.NormFloat64())*(3+radius/s.unit)
		size := s.unit * (0.12 + 0.55*math.Pow(rand.Float64(), 3))
		// Fast droplets land stretched along their path.
		for stretch := range 4 {
			d := distance + float64(stretch)*size*0.5
			s.dot(m, x+math.Cos(angle)*d, y+math.Sin(angle)*d, size*(1-0.17*float64(stretch)), 0.85)
		}
	}
}
