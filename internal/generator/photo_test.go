package generator

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bradsec/gocamo/internal/config"
)

// splitPhoto is dark on the left and light on the right.
func splitPhoto(width, height, boundary int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			c := color.RGBA{R: 30, G: 50, B: 20, A: 255}
			if x >= boundary {
				c = color.RGBA{R: 200, G: 190, B: 140, A: 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func savePhoto(t *testing.T, img image.Image) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "photo.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestOKLab_RoundTrip(t *testing.T) {
	for r := 0; r < 256; r += 15 {
		for g := 0; g < 256; g += 15 {
			for b := 0; b < 256; b += 15 {
				want := color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255}
				if got := fromOKLab(toOKLab(want)); got != want {
					t.Fatalf("round trip of %v = %v", want, got)
				}
			}
		}
	}
}

func TestAverageColor_LinearLight(t *testing.T) {
	img := image.NewRGBA(image.Rect(5, 5, 7, 6))
	img.Set(5, 5, color.Black)
	img.Set(6, 5, color.White)
	// Half the light of white is sRGB 188, not 128.
	if got, want := averageColor(img, img.Bounds()), (color.RGBA{R: 188, G: 188, B: 188, A: 255}); got != want {
		t.Errorf("averageColor() = %v, want %v", got, want)
	}
}

func TestExtractColors_RepeatableAndMeasured(t *testing.T) {
	thumbnail := averageThumbnail(splitPhoto(400, 400, 100), 300, 300)
	first, err := extractColors(t.Context(), thumbnail, 2)
	if err != nil {
		t.Fatal(err)
	}
	for range 5 {
		again, err := extractColors(t.Context(), thumbnail, 2)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(first, again) {
			t.Fatalf("palette changed between runs: %v then %v", first, again)
		}
	}
	palette, shares := measureShares(thumbnail, first)
	if len(palette) != 2 || palette[0].R < palette[1].R {
		t.Fatalf("palette = %v, want the light majority first", palette)
	}
	if math.Abs(shares[0]-0.75) > 0.02 || math.Abs(shares[1]-0.25) > 0.02 {
		t.Errorf("shares = %v, want 0.75 and 0.25", shares)
	}
}

func TestImageGenerator_StylesUsePhotoShares(t *testing.T) {
	path := savePhoto(t, splitPhoto(300, 300, 90))
	for _, style := range config.PatternTypes {
		for _, guided := range []bool{false, true} {
			t.Run(style, func(t *testing.T) {
				cfg := &config.Config{Width: 480, Height: 480, BasePixelSize: 4, PatternType: "image", KValue: 2, Style: style, Guided: guided}
				img, colors, err := (&ImageGenerator{InputFile: path}).Generate(t.Context(), cfg, nil)
				if err != nil {
					t.Fatal(err)
				}
				sortColors(colors)
				got := coverage(img, colors)
				if math.Abs(got[0]-0.3) > 0.05 || math.Abs(got[1]-0.7) > 0.05 {
					t.Errorf("guided=%v: coverage = %v, want 0.3 dark and 0.7 light", guided, got)
				}
			})
		}
	}
}

func TestImageGenerator_GuideSteersPlacement(t *testing.T) {
	path := savePhoto(t, splitPhoto(300, 300, 150))
	for _, style := range config.PatternTypes {
		t.Run(style, func(t *testing.T) {
			cfg := &config.Config{Width: 600, Height: 600, BasePixelSize: 4, PatternType: "image", KValue: 2, Style: style, Guided: true}
			img, colors, err := (&ImageGenerator{InputFile: path}).Generate(t.Context(), cfg, nil)
			if err != nil {
				t.Fatal(err)
			}
			sortColors(colors)
			halves := img.(*image.NRGBA)
			left := coverage(halves.SubImage(image.Rect(0, 0, 300, 600)), colors)[0]
			right := coverage(halves.SubImage(image.Rect(300, 0, 600, 600)), colors)[0]
			if left < right+0.2 {
				t.Errorf("dark covers %.2f of the dark half and %.2f of the light half", left, right)
			}
			// The pattern has to survive: neither half may turn solid.
			if left > 0.98 || right < 0.02 {
				t.Errorf("photo shows through: dark covers %.2f left, %.2f right", left, right)
			}
		})
	}
}

func TestImageGenerator_StyleEdgeCases(t *testing.T) {
	plain := savePhoto(t, splitPhoto(20, 20, 0))
	cfg := &config.Config{Width: 40, Height: 40, BasePixelSize: 4, PatternType: "image", KValue: 4, Style: "multicam", Guided: true}
	if _, _, err := (&ImageGenerator{InputFile: plain}).Generate(t.Context(), cfg, nil); err == nil || !strings.Contains(err.Error(), "only one distinct color") {
		t.Errorf("single-color photo: error = %v", err)
	}

	photo := savePhoto(t, splitPhoto(17, 3, 5))
	for _, style := range config.PatternTypes {
		for _, size := range []image.Point{{1, 1}, {4, 200}, {200, 4}, {7, 13}} {
			cfg := &config.Config{Width: size.X, Height: size.Y, BasePixelSize: 4, PatternType: "image", KValue: 5, Style: style, Guided: true}
			_, _, err := (&ImageGenerator{InputFile: photo}).Generate(t.Context(), cfg, nil)
			// The crop can leave a single color, which is reported cleanly.
			if err != nil && !strings.Contains(err.Error(), "only one distinct color") {
				t.Errorf("%s at %v: %v", style, size, err)
			}
		}
	}
}

func TestExistingImageFile(t *testing.T) {
	photo := savePhoto(t, splitPhoto(60, 60, 20))
	out := t.TempDir()
	cfg := &config.Config{Width: 40, Height: 40, BasePixelSize: 4, PatternType: "image", KValue: 2, Style: "leaf"}
	if path, err := ExistingImageFile(t.Context(), cfg, photo, 0, out); err != nil || path != "" {
		t.Fatalf("empty directory: %q, %v", path, err)
	}
	if err := GenerateFromImage(t.Context(), cfg, photo, 0, out); err != nil {
		t.Fatal(err)
	}
	path, err := ExistingImageFile(t.Context(), cfg, photo, 0, out)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); path == "" || err != nil || !strings.Contains(path, "_leaf_k2_") {
		t.Errorf("existing file not found: %q, %v", path, err)
	}
	guided := *cfg
	guided.Guided = true
	if path, err := ExistingImageFile(t.Context(), &guided, photo, 0, out); err != nil || path != "" {
		t.Errorf("guided output should have its own name: %q, %v", path, err)
	}
}

func TestGenerateFromImage_ManyColors(t *testing.T) {
	photo := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for i := range 64 * 64 {
		photo.SetRGBA(i%64, i/64, color.RGBA{R: uint8(i % 64 * 4), G: uint8(i / 64 * 4), B: 90, A: 255})
	}
	path := savePhoto(t, photo)
	for _, style := range []string{"", "blob"} {
		out := t.TempDir()
		cfg := &config.Config{Width: 64, Height: 64, BasePixelSize: 4, PatternType: "image", KValue: 256, Style: style}
		if err := GenerateFromImage(t.Context(), cfg, path, 0, out); err != nil {
			t.Fatalf("style %q: %v", style, err)
		}
		files, err := os.ReadDir(out)
		if err != nil || len(files) != 1 || !strings.Contains(files[0].Name(), "_plus244_") {
			t.Errorf("style %q: files = %v, %v", style, files, err)
		}
	}
}

func TestImageGenerator_OutputUsesOnlyMainColors(t *testing.T) {
	cfg := &config.Config{Width: 120, Height: 120, BasePixelSize: 4, PatternType: "image", KValue: 5}
	img, colors, err := (&ImageGenerator{InputFile: "../../input/photo_jungle.jpg"}).Generate(t.Context(), cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	total := 0.0
	for _, share := range coverage(img, colors) {
		total += share
	}
	if math.Abs(total-1) > 1e-9 {
		t.Errorf("main colors cover %.4f of the image, want all of it", total)
	}
}
