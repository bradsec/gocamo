package generator

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/bradsec/gocamo/pkg/config"
)

var testPalette = []color.RGBA{
	{R: 0x5a, G: 0x6b, B: 0x3c, A: 255},
	{R: 0xd4, G: 0xc5, B: 0xa7, A: 255},
	{R: 0x4a, G: 0x3f, B: 0x2a, A: 255},
	{R: 0x2d, G: 0x36, B: 0x2a, A: 255},
}

var allGenerators = map[string]Generator{
	"woodland": &WoodlandGenerator{},
	"multicam": &MulticamGenerator{},
	"blocks":   &BlocksGenerator{},
	"blob":     &BlobGenerator{},
	"marpat":   &MarpatGenerator{},
	"fleck":    &FleckGenerator{},
	"leaf":     &LeafGenerator{},
}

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
				// Multicam blends its mid tones, so only its crisp lightest
				// and darkest colours have a countable share.
				if name == "multicam" && (i == 0 || i == 2) {
					continue
				}
				if math.Abs(got[i]-want[i]) > 0.04 {
					t.Errorf("colour %d covers %.3f, want %.2f", i, got[i], want[i])
				}
			}
		})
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
							if _, _, _, a := img.At(x, y).RGBA(); a != 0xffff {
								t.Fatalf("pixel %d,%d is not opaque", x, y)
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
