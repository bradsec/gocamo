package generator

import (
	"context"
	cryptorand "crypto/rand"
	"errors"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/bradsec/gocamo/internal/utils"
	"github.com/bradsec/gocamo/pkg/config"
)

// Generator defines the interface for all camouflage pattern generators.
// Implementations create different types of camouflage patterns (blob, box, image-based).
type Generator interface {
	Generate(ctx context.Context, cfg *config.Config, colors []color.RGBA) (image.Image, error)
}

// GeneratePattern creates a camouflage pattern image using the specified color palette and pattern type.
// It generates a pattern based on the configuration settings including pattern type (blob or box),
// dimensions, and visual effects. The generated image is saved to the output directory with a
// descriptive filename that includes the pattern index, color palette name, color codes, pattern type,
// and dimensions.
//
// Parameters:
//   - ctx: Context for cancellation and timeout control
//   - cfg: Configuration containing pattern type, dimensions, and visual effects settings
//   - camo: Color palette containing the name and hex color codes to use
//   - index: Sequential number for the generated pattern (used in filename)
//   - outputPath: Directory path where the generated image will be saved
//
// Returns an error if the color palette is empty, color conversion fails, pattern type is unknown,
// pattern generation fails, or file saving fails.
func GeneratePattern(ctx context.Context, cfg *config.Config, camo config.CamoColors, index int, outputPath string) error {
	if len(camo.Colors) == 0 {
		return fmt.Errorf("no colors provided in color palette")
	}

	colors, err := utils.HexToRGBA(camo.Colors)
	if err != nil {
		return fmt.Errorf("error converting hex to RGBA: %w", err)
	}

	// Jobs share the same Config pointer across worker goroutines and
	// SetColorRatios writes cfg.ColorRatios, so mutate a per-job copy.
	localCfg := *cfg
	if err := localCfg.SetColorRatios(len(colors)); err != nil {
		return fmt.Errorf("error setting color ratios: %w", err)
	}
	cfg = &localCfg

	var gen Generator
	switch cfg.PatternType {
	case "woodland":
		gen = &WoodlandGenerator{}
	case "multicam":
		gen = &MulticamGenerator{}
	case "blocks":
		gen = &BlocksGenerator{}
	case "blob":
		gen = &BlobGenerator{}
	case "marpat":
		gen = &MarpatGenerator{}
	case "fleck":
		gen = &FleckGenerator{}
	case "leaf":
		gen = &LeafGenerator{}
	default:
		return fmt.Errorf("unknown pattern type: %s", cfg.PatternType)
	}

	img, err := gen.Generate(ctx, cfg, colors)
	if err != nil {
		return fmt.Errorf("error generating pattern: %w", err)
	}

	colorCodes := make([]string, len(camo.Colors))
	for i, hex := range camo.Colors {
		colorCodes[i] = strings.TrimPrefix(hex, "#")
	}
	colorCodesStr := strings.Join(colorCodes, "_")

	patternName := cfg.PatternType

	fileName := patternFileName(cfg, camo, index, colorCodesStr, patternName)
	filePath := filepath.Join(outputPath, fileName)

	return saveImageToFile(img, filePath, cfg.ExistingFiles)
}

// PatternFileName returns the output filename for a palette-based generation job.
func PatternFileName(cfg *config.Config, camo config.CamoColors, index int) string {
	colorCodes := make([]string, len(camo.Colors))
	for i, hex := range camo.Colors {
		colorCodes[i] = strings.TrimPrefix(hex, "#")
	}
	return patternFileName(cfg, camo, index, strings.Join(colorCodes, "_"), cfg.PatternType)
}

func patternFileName(cfg *config.Config, camo config.CamoColors, index int, colorCodes, patternName string) string {
	return fmt.Sprintf(
		"gocamo_%03d_%s_%s_%s_w%dx%d.png",
		index,
		sanitizeName(camo.Name),
		colorCodes,
		patternName,
		cfg.Width,
		cfg.Height,
	)
}

// unsafeNameChars matches every character not allowed in generated filenames.
var unsafeNameChars = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

// sanitizeName makes a palette name safe for use in an output filename.
// Palette names come from user-supplied JSON and must not be able to inject
// path separators or other special characters into the output path.
func sanitizeName(name string) string {
	name = unsafeNameChars.ReplaceAllString(name, "_")
	name = strings.Trim(name, "_")
	if name == "" {
		return "palette"
	}
	return name
}

// GenerateFromImage creates a camouflage pattern by analyzing an input image and extracting its dominant colors.
// It uses k-means clustering to identify the main colors from the input image, then generates a
// camouflage pattern using those colors. The process includes image preprocessing with max pooling
// and Laplacian filtering to enhance edge detection and color extraction.
//
// Parameters:
//   - ctx: Context for cancellation and timeout control
//   - cfg: Configuration containing dimensions, k-value for clustering, and visual effects settings
//   - imagePath: Path to the input image file to analyze for color extraction
//   - index: Sequential number for the generated pattern (used in filename)
//   - outputPath: Directory path where the generated image will be saved
//
// The generated filename includes the source image name, index, extracted color codes,
// k-value used for clustering, and final dimensions.
//
// Returns an error if the image cannot be loaded, pattern generation fails, or file saving fails.
func GenerateFromImage(ctx context.Context, cfg *config.Config, imagePath string, index int, outputPath string) error {
	gen := &ImageGenerator{InputFile: imagePath}

	img, mainColors, err := gen.Generate(ctx, cfg, nil)
	if err != nil {
		return fmt.Errorf("error generating pattern from image %s: %w", imagePath, err)
	}

	// Sort the main colors
	sortColors(mainColors)

	// Convert main colors to hex for filename
	hexColors := make([]string, len(mainColors))
	for i, c := range mainColors {
		hexColors[i] = fmt.Sprintf("%02x%02x%02x", c.R, c.G, c.B)
	}
	colorCodesStr := strings.Join(hexColors, "_")

	baseName := filepath.Base(imagePath)
	fileName := fmt.Sprintf("gocamo_from_image_%s_%03d_%s_k%d_w%dx%d.png",
		strings.TrimSuffix(baseName, filepath.Ext(baseName)),
		index, colorCodesStr, cfg.KValue, cfg.Width, cfg.Height)
	filePath := filepath.Join(outputPath, fileName)

	if err := saveImageToFile(img, filePath, cfg.ExistingFiles); err != nil {
		return fmt.Errorf("error saving image %s: %w", filePath, err)
	}

	return nil
}

func saveImageToFile(img image.Image, filePath, existingPolicy string) (err error) {
	root, err := os.OpenRoot(filepath.Dir(filePath))
	if err != nil {
		return fmt.Errorf("error opening output directory: %w", err)
	}
	defer func() {
		err = errors.Join(err, root.Close())
	}()
	name := filepath.Base(filePath)
	output := name
	switch existingPolicy {
	case "overwrite":
		output = ".gocamo-" + cryptorand.Text()
	case "skip":
		if _, err := root.Stat(name); err == nil {
			return nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("error checking existing file: %w", err)
		}
	}

	f, err := root.OpenFile(output, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("error creating file: %w", err)
	}
	if err := errors.Join(utils.SaveImage(img, f), f.Close()); err != nil {
		return errors.Join(fmt.Errorf("error saving image: %w", err), root.Remove(output))
	}
	if existingPolicy == "overwrite" {
		if err := root.Rename(output, name); err != nil {
			return errors.Join(fmt.Errorf("error replacing image: %w", err), root.Remove(output))
		}
	}
	return nil
}

func sortColors(colors []color.RGBA) {
	slices.SortFunc(colors, func(a, b color.RGBA) int {
		return (int(a.R) + int(a.G) + int(a.B)) - (int(b.R) + int(b.G) + int(b.B))
	})
}
