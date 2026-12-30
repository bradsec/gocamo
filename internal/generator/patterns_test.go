package generator

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/bradsec/gocamo/internal/config"
)

var testPalette = []color.RGBA{
	{R: 0x5a, G: 0x6b, B: 0x3c, A: 255},
	{R: 0xd4, G: 0xc5, B: 0xa7, A: 255},
	{R: 0x4a, G: 0x3f, B: 0x2a, A: 255},
	{R: 0x2d, G: 0x36, B: 0x2a, A: 255},
}

var allGenerators = func() map[string]Generator {
	generators := make(map[string]Generator)
	for _, name := range config.PatternTypes {
		gen, err := newGenerator(name, nil)
		if err != nil {
			panic(err)
		}
		generators[name] = gen
	}
	return generators
}()

func generateForTest(t *testing.T, gen Generator, cfg *config.Config, colors []color.RGBA) image.Image {
	t.Helper()
	if err := cfg.SetColorRatios(len(colors)); err != nil {
		t.Fatal(err)
	}
	img, err := gen.Generate(t.Context(), cfg, colors)
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	if want := image.Rect(0, 0, cfg.Width, cfg.Height); img.Bounds() != want {
		t.Fatalf("bounds = %v, want %v", img.Bounds(), want)
	}
	return img
}

// coverage returns the fraction of the image in each exact palette colour.
func coverage(img image.Image, colors []color.RGBA) []float64 {
	counts := make(map[color.RGBA]int)
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			counts[color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)]++
		}
	}
	shares := make([]float64, len(colors))
	for i, c := range colors {
		shares[i] = float64(counts[c]) / float64(b.Dx()*b.Dy())
	}
	return shares
}

func TestGenerators_HonourColorRatios(t *testing.T) {
	want := []float64{0.4, 0.1, 0.2, 0.3}
	for name, gen := range allGenerators {
		t.Run(name, func(t *testing.T) {
			cfg := &config.Config{Width: 600, Height: 600, BasePixelSize: 4, RatiosString: "4,1,2,3"}
			got := coverage(generateForTest(t, gen, cfg, testPalette), testPalette)
			for i := range want {
				if math.Abs(got[i]-want[i]) > 0.04 {
					t.Errorf("colour %d covers %.3f, want %.2f", i, got[i], want[i])
				}
			}
		})
	}
}

// One dominant colour used to exhaust fleck's spots and let leaf's veins
// overrun the small shares.
func TestGenerators_HonourLopsidedRatios(t *testing.T) {
	for name, gen := range allGenerators {
		for dominant := range testPalette {
			t.Run(fmt.Sprintf("%s/%d", name, dominant), func(t *testing.T) {
				ratios := []string{"1", "1", "1", "1"}
				ratios[dominant] = "40"
				cfg := &config.Config{Width: 600, Height: 600, BasePixelSize: 4, RatiosString: strings.Join(ratios, ",")}
				got := coverage(generateForTest(t, gen, cfg, testPalette), testPalette)
				for i, share := range got {
					want := 1.0 / 43
					if i == dominant {
						want = 40.0 / 43
					}
					if math.Abs(share-want) > 0.04 || share == 0 {
						t.Errorf("colour %d covers %.3f, want %.3f", i, share, want)
					}
				}
			})
		}
	}
}

// Narrow grids used to panic in woodland and multicam.
func TestGenerators_ExtremeShapesAndPalettes(t *testing.T) {
	sizes := []struct{ width, height, pixel int }{
		{1, 1, 4}, {4, 200, 4}, {200, 4, 4}, {12, 160, 4}, {7, 13, 4}, {100, 100, 50},
	}
	for name, gen := range allGenerators {
		for _, size := range sizes {
			for _, numColors := range []int{2, 3, 5, 9} {
				t.Run(fmt.Sprintf("%s/%dx%d/%d", name, size.width, size.height, numColors), func(t *testing.T) {
					colors := make([]color.RGBA, numColors)
					for i := range colors {
						colors[i] = color.RGBA{R: uint8(i * 25), G: uint8(i * 20), B: uint8(i * 15), A: 255}
					}
					cfg := &config.Config{Width: size.width, Height: size.height, BasePixelSize: size.pixel}
					img := generateForTest(t, gen, cfg, colors)
					for y := range size.height {
						for x := range size.width {
							if !slices.Contains(colors, color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)) {
								t.Fatalf("pixel %d,%d is outside palette", x, y)
							}
						}
					}
				})
			}
		}
	}
}

func TestTonalShares(t *testing.T) {
	order := lightToDark(testPalette)
	if order[0] != 1 || order[3] != 3 {
		t.Fatalf("lightToDark() = %v, want tan first and dark green last", order)
	}

	signature := tonalShares(&config.Config{}, order, 0.2, 0.1)
	for i, want := range []float64{0.35, 0.2, 0.35, 0.1} {
		if math.Abs(signature[i]-want) > 1e-9 {
			t.Errorf("default share %d = %v, want %v", i, signature[i], want)
		}
	}

	cfg := &config.Config{RatiosString: "equal"}
	if err := cfg.SetColorRatios(4); err != nil {
		t.Fatal(err)
	}
	for i, share := range tonalShares(cfg, order, 0.2, 0.1) {
		if share != 0.25 {
			t.Errorf("explicit equal share %d = %v, want 0.25", i, share)
		}
	}
}

func BenchmarkGenerators(b *testing.B) {
	for name, gen := range allGenerators {
		b.Run(name, func(b *testing.B) {
			cfg := &config.Config{Width: 1500, Height: 1500, BasePixelSize: 4}
			if err := cfg.SetColorRatios(len(testPalette)); err != nil {
				b.Fatal(err)
			}
			for b.Loop() {
				if _, err := gen.Generate(b.Context(), cfg, testPalette); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestPatternGeometry(t *testing.T) {
	for _, name := range []string{"tigerstripe", "vertikalka"} {
		t.Run(name, func(t *testing.T) {
			gen, err := newGenerator(name, nil)
			if err != nil {
				t.Fatal(err)
			}
			cfg := &config.Config{Width: 600, Height: 600, BasePixelSize: 4}
			img := generateForTest(t, gen, cfg, testPalette)
			across, down := 0, 0
			for y := range cfg.Height {
				for x := range cfg.Width {
					p := img.At(x, y)
					if x > 0 && p != img.At(x-1, y) {
						across++
					}
					if y > 0 && p != img.At(x, y-1) {
						down++
					}
				}
			}
			switch name {
			case "tigerstripe":
				if down <= across {
					t.Errorf("expected horizontal strokes, transitions across %d down %d", across, down)
				}
			case "vertikalka":
				if across <= down {
					t.Errorf("expected vertical strokes, transitions across %d down %d", across, down)
				}
			}
		})
	}
}

// TestPatternScale keeps shapes a similar size across types at the same base
// pixel size. Types textured with dots or veins are left out because
// their run lengths measure the texture, not the shapes.
func TestPatternScale(t *testing.T) {
	const pixel = 4
	for name, gen := range allGenerators {
		if slices.Contains([]string{"fleck", "leaf"}, name) {
			continue
		}
		t.Run(name, func(t *testing.T) {
			cfg := &config.Config{Width: 1200, Height: 1200, BasePixelSize: pixel}
			img := generateForTest(t, gen, cfg, testPalette)
			// Weighting runs by length gives the run a random point falls in.
			meanRun := func(at func(i, j int) color.Color) float64 {
				squares := 0
				for i := 0; i < 1200; i += 4 {
					run := 1
					for j := 1; j < 1200; j++ {
						if at(i, j) == at(i, j-1) {
							run++
							continue
						}
						squares += run * run
						run = 1
					}
					squares += run * run
				}
				return float64(squares) / (300 * 1200)
			}
			across := meanRun(func(i, j int) color.Color { return img.At(j, i) })
			down := meanRun(func(i, j int) color.Color { return img.At(i, j) })
			if size := math.Sqrt(across*down) / pixel; size < 9.5 || size > 26 {
				t.Errorf("shapes average %.1f base pixels, want 9.5 to 26", size)
			}
		})
	}
}

func TestLeafOutline(t *testing.T) {
	for _, lobes := range []float64{0, 3, 4} {
		l := leaf{length: 100, width: 20, cos: 1, lobes: lobes, phase: 1, unit: 5}
		for i := 1; i < 100; i++ {
			along := float64(i) / l.length
			scale := 1 + 0.07*math.Sin(9*along+l.phase)
			if lobes > 0 {
				scale = 0.78 + 0.32*math.Cos(2*math.Pi*lobes*along+math.Pi)
			}
			edge := l.width * math.Sin(math.Pi*math.Pow(along, 0.75)) * scale
			for _, offset := range []float64{-1e-8, 1e-8} {
				inside, _ := l.locate(float64(i)-50, edge+offset)
				if inside != (offset < 0) {
					t.Fatalf("lobes=%g along=%g offset=%g: inside=%t", lobes, along, offset, inside)
				}
			}
		}
	}
}
