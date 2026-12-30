package web

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"slices"
	"testing"

	"github.com/bradsec/gocamo/internal/config"
)

func TestRender(t *testing.T) {
	for _, pattern := range config.PatternTypes {
		t.Run(pattern, func(t *testing.T) {
			opts := Options{[]string{"#123456", "#aBCdef", "#000000", "#FFFFFF"}, pattern, 96, 64, 5, ""}
			img, block, err := Render(t.Context(), opts)
			if err != nil {
				t.Fatal(err)
			}
			if img.Bounds() != image.Rect(0, 0, 96, 64) || img.Stride != 384 || len(img.Pix) != 384*64 || block != 4 {
				t.Fatalf("bounds %v stride %d block %d", img.Bounds(), img.Stride, block)
			}
			palette := []color.NRGBA{{18, 52, 86, 255}, {171, 205, 239, 255}, {0, 0, 0, 255}, {255, 255, 255, 255}}
			for y := range opts.Height {
				for x := range opts.Width {
					if c := img.NRGBAAt(x, y); !slices.Contains(palette, c) {
						t.Fatalf("unexpected color %v", c)
					}
				}
			}
		})
	}
}

func TestLimits(t *testing.T) {
	if err := checkSize(3840, 2160); err != nil {
		t.Fatal(err)
	}
	colors := []string{"#123456", "#abcdef"}
	for _, size := range [][2]int{{63, 64}, {3841, 64}, {64, 63}, {64, 3841}, {3840, 2161}} {
		w, h := size[0], size[1]
		if _, _, err := Render(t.Context(), Options{colors, "blocks", w, h, 2, ""}); err == nil {
			t.Errorf("render accepted %v", size)
		}
		if _, err := EncodePNG(make([]byte, w*h*4), w, h); err == nil {
			t.Errorf("encode accepted %v", size)
		}
	}
	for _, opts := range []Options{
		{colors[:1], "blocks", 64, 64, 2, ""},
		{slices.Repeat(colors, 7), "blocks", 64, 64, 2, ""},
		{[]string{"123456", "#abcdef"}, "blocks", 64, 64, 2, ""},
		{[]string{"#123", "#abcdef"}, "blocks", 64, 64, 2, ""},
		{[]string{"#12345z", "#abcdef"}, "blocks", 64, 64, 2, ""},
		{colors, "image", 64, 64, 2, ""},
		{colors, "blocks", 64, 64, 1, ""},
		{colors, "blocks", 64, 64, 33, ""},
		{colors, "blocks", 64, 64, 2, "1,2"},
	} {
		if _, _, err := Render(t.Context(), opts); err == nil {
			t.Errorf("accepted %+v", opts)
		}
	}
	for _, n := range []int{64*64*4 - 1, 64*64*4 + 1} {
		if _, err := EncodePNG(make([]byte, n), 64, 64); err == nil {
			t.Errorf("accepted %d bytes", n)
		}
	}
}

func TestEncodePNG(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 80))
	for i := range img.Pix {
		img.Pix[i] = byte(i)
	}
	data, err := EncodePNG(img.Pix, 64, 80)
	if err != nil {
		t.Fatal(err)
	}
	got, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if got.Bounds() != img.Bounds() || !bytes.Equal(got.(*image.NRGBA).Pix, img.Pix) {
		t.Fatal("PNG round trip changed image")
	}
}
