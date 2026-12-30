// Package web draws camouflage for the web app, with lower limits than the CLI.
package web

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"regexp"
	"slices"

	"github.com/bradsec/gocamo/internal/config"
	"github.com/bradsec/gocamo/internal/generator"
	"github.com/bradsec/gocamo/internal/imagefile"
)

const (
	MinSide   = 64
	MaxSide   = 3840
	MaxPixels = 3840 * 2160
	MinBlock  = 2
	MaxBlock  = 32
	MinColors = 2
	MaxColors = 12
)

// Options holds the settings chosen on the page.
type Options struct {
	Colors    []string `json:"colors"`
	Pattern   string   `json:"pattern"`
	Width     int      `json:"width"`
	Height    int      `json:"height"`
	BlockSize int      `json:"blockSize"`
	Ratios    string   `json:"ratios"`
}

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func checkSize(width, height int) error {
	if width < MinSide || width > MaxSide || height < MinSide || height > MaxSide {
		return fmt.Errorf("width and height must each be between %d and %d pixels", MinSide, MaxSide)
	}
	if width*height > MaxPixels {
		return fmt.Errorf("image must not exceed %d pixels", MaxPixels)
	}
	return nil
}

// Render validates opts and draws the pattern. It also returns the block size
// used, which can differ from the requested one to fit the image.
func Render(ctx context.Context, opts Options) (*image.NRGBA, int, error) {
	if err := checkSize(opts.Width, opts.Height); err != nil {
		return nil, 0, err
	}
	if opts.BlockSize < MinBlock || opts.BlockSize > MaxBlock {
		return nil, 0, fmt.Errorf("choose a block size between %d and %d", MinBlock, MaxBlock)
	}
	if len(opts.Colors) < MinColors || len(opts.Colors) > MaxColors {
		return nil, 0, fmt.Errorf("choose between %d and %d colors", MinColors, MaxColors)
	}
	for _, c := range opts.Colors {
		if !hexColor.MatchString(c) {
			return nil, 0, errors.New("use six-digit colors like #123ABC")
		}
	}
	if !slices.Contains(config.PatternTypes, opts.Pattern) {
		return nil, 0, errors.New("choose a valid pattern")
	}
	switch opts.Ratios {
	case "", "equal", "random", "milspec":
	default:
		return nil, 0, errors.New("choose default, equal, random or milspec ratios")
	}
	cfg := config.Config{Width: opts.Width, Height: opts.Height, BasePixelSize: opts.BlockSize, PatternType: opts.Pattern, RatiosString: opts.Ratios}
	cfg.BasePixelSize = cfg.AdjustBasePixelSize()
	img, err := generator.RenderPattern(ctx, &cfg, opts.Colors)
	if err != nil {
		return nil, 0, err
	}
	rect := image.Rect(0, 0, opts.Width, opts.Height)
	if n, ok := img.(*image.NRGBA); ok && n.Rect == rect && n.Stride == 4*opts.Width {
		return n, cfg.BasePixelSize, nil
	}
	dst := image.NewNRGBA(rect)
	draw.Draw(dst, rect, img, img.Bounds().Min, draw.Src)
	return dst, cfg.BasePixelSize, nil
}

// EncodePNG turns the RGBA pixels of a drawing into a PNG file.
func EncodePNG(pix []byte, width, height int) ([]byte, error) {
	if err := checkSize(width, height); err != nil {
		return nil, err
	}
	if len(pix) != 4*width*height {
		return nil, errors.New("pixel data does not match the image size")
	}
	img := &image.NRGBA{Pix: pix, Stride: 4 * width, Rect: image.Rect(0, 0, width, height)}
	var buf bytes.Buffer
	if err := imagefile.Save(img, &buf); err != nil {
		return nil, fmt.Errorf("could not save PNG: %w", err)
	}
	return buf.Bytes(), nil
}
