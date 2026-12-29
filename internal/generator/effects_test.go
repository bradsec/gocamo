package generator

import (
	"context"
	"errors"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/bradsec/gocamo/internal/config"
)

func flatImage(width, height int, c color.RGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	return img
}

// change is the mean absolute channel difference from a flat color in the rows
// from top to bottom.
func change(t *testing.T, img *image.NRGBA, from color.RGBA, top, bottom int) float64 {
	t.Helper()
	sum := 0.0
	for y := top; y < bottom; y++ {
		for x := range img.Rect.Dx() {
			c := img.NRGBAAt(x, y)
			if c.A != 255 {
				t.Fatalf("pixel %d,%d is not opaque", x, y)
			}
			sum += math.Abs(float64(c.R)-float64(from.R)) + math.Abs(float64(c.G)-float64(from.G)) + math.Abs(float64(c.B)-float64(from.B))
		}
	}
	return sum / float64(3*img.Rect.Dx()*(bottom-top))
}

func TestMaterialEffects_StrengthFollowsLevel(t *testing.T) {
	base := testPalette[0]
	for _, effect := range config.EffectNames {
		t.Run(effect, func(t *testing.T) {
			// Marks are random, so only the far ends of the scale are compared.
			previous := 0.0
			for _, level := range []string{"light", "heavy"} {
				img := flatImage(600, 600, base)
				cfg := &config.Config{Effects: effect, EffectLevel: level}
				if err := applyEffects(t.Context(), img, cfg, testPalette, 4); err != nil {
					t.Fatal(err)
				}
				got := change(t, img, base, 0, 600)
				if got <= previous {
					t.Errorf("%s changes pixels by %.2f, want more than %.2f", level, got, previous)
				}
				previous = got
			}
		})
	}
}

// The pattern can be applied at any angle, so dirt must not favour one side.
func TestMaterialEffects_DirtHasNoDirection(t *testing.T) {
	base := testPalette[3]
	top, bottom := 0.0, 0.0
	for range 6 {
		img := flatImage(800, 800, base)
		if err := applyEffects(t.Context(), img, &config.Config{Effects: "dirt"}, testPalette, 1); err != nil {
			t.Fatal(err)
		}
		top += change(t, img, base, 0, 400)
		bottom += change(t, img, base, 400, 800)
	}
	if ratio := bottom / top; ratio < 0.9 || ratio > 1.1 {
		t.Errorf("dirt on the bottom half is %.2f times the top half, want about 1", ratio)
	}
}

func TestMaterialEffects_AnyShape(t *testing.T) {
	cfg := &config.Config{Effects: "fabric,worn,scratch,dirt", EffectLevel: "heavy"}
	for _, size := range []struct{ width, height, pixel int }{{1, 1, 1}, {1, 300, 1}, {300, 1, 1}, {64, 64, 64}, {7, 13, 1}} {
		img := flatImage(size.width, size.height, testPalette[1])
		if err := applyEffects(t.Context(), img, cfg, testPalette, size.pixel); err != nil {
			t.Errorf("%+v: %v", size, err)
		}
		change(t, img, testPalette[1], 0, size.height)
	}
}

func TestMaterialEffects_Cancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for _, effect := range config.EffectNames {
		img := flatImage(32, 32, testPalette[0])
		if err := applyEffects(ctx, img, &config.Config{Effects: effect}, testPalette, 4); !errors.Is(err, context.Canceled) {
			t.Errorf("%s: error = %v, want context.Canceled", effect, err)
		}
	}
}

func TestMaterialEffects_ReachEveryGenerator(t *testing.T) {
	for name, gen := range allGenerators {
		cfg := &config.Config{Width: 80, Height: 80, BasePixelSize: 4, Effects: "fabric"}
		total := 0.0
		for _, share := range coverage(generateForTest(t, gen, cfg, testPalette), testPalette) {
			total += share
		}
		if total > 0.5 {
			t.Errorf("%s: %.0f%% of pixels kept their palette color", name, total*100)
		}
	}
	cfg := &config.Config{Width: 80, Height: 80, BasePixelSize: 4, PatternType: "image", KValue: 4, Effects: "fabric"}
	img, colors, err := (&ImageGenerator{InputFile: "../../input/photo_jungle.jpg"}).Generate(t.Context(), cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	total := 0.0
	for _, share := range coverage(img, colors) {
		total += share
	}
	if total > 0.5 {
		t.Errorf("photo: %.0f%% of pixels kept their palette color", total*100)
	}
}
