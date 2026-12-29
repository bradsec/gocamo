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

	"github.com/bradsec/gocamo/internal/config"
	"github.com/bradsec/gocamo/internal/hexcolor"
	"github.com/bradsec/gocamo/internal/imagefile"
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
	img, err := RenderPattern(ctx, cfg, camo.Colors)
	if err != nil {
		return err
	}

	fileName := PatternFileName(cfg, camo, index)
	filePath := filepath.Join(outputPath, fileName)

	return saveImageToFile(img, filePath, cfg.ExistingFiles)
}

// RenderPattern draws the pattern type in cfg with the given hex colors and
// returns the image without saving it. It does not modify cfg.
func RenderPattern(ctx context.Context, cfg *config.Config, hexColors []string) (image.Image, error) {
	if err := cfg.ValidateResources(); err != nil {
		return nil, err
	}
	if len(hexColors) == 0 {
		return nil, fmt.Errorf("no colors provided in color palette")
	}

	colors, err := hexcolor.ToRGBA(hexColors)
	if err != nil {
		return nil, fmt.Errorf("error converting hex to RGBA: %w", err)
	}

	// Jobs share the same Config pointer across worker goroutines and
	// SetColorRatios writes cfg.ColorRatios, so mutate a per-job copy.
	localCfg := *cfg
	if err := localCfg.SetColorRatios(len(colors)); err != nil {
		return nil, fmt.Errorf("error setting color ratios: %w", err)
	}
	cfg = &localCfg

	gen, err := newGenerator(cfg.PatternType, nil)
	if err != nil {
		return nil, err
	}

	img, err := gen.Generate(ctx, cfg, colors)
	if err != nil {
		return nil, fmt.Errorf("error generating pattern: %w", err)
	}

	return img, nil
}

// newGenerator returns the generator for a palette pattern type. A non-nil
// guide steers where it places each color.
func newGenerator(patternType string, guide *photoGuide) (Generator, error) {
	switch patternType {
	case "woodland":
		return &WoodlandGenerator{guide: guide}, nil
	case "multicam":
		return &MulticamGenerator{guide: guide}, nil
	case "blocks":
		return &BlocksGenerator{guide: guide}, nil
	case "blob":
		return &BlobGenerator{guide: guide}, nil
	case "marpat":
		return &MarpatGenerator{guide: guide}, nil
	case "fleck":
		return &FleckGenerator{guide: guide}, nil
	case "leaf":
		return &LeafGenerator{guide: guide}, nil
	case "tigerstripe":
		return &TigerstripeGenerator{guide: guide}, nil
	case "dpm":
		return &DpmGenerator{guide: guide}, nil
	case "m90":
		return &M90Generator{guide: guide}, nil
	case "frogskin":
		return &FrogskinGenerator{guide: guide}, nil
	case "chocolatechip":
		return &ChocolatechipGenerator{guide: guide}, nil
	case "vertikalka":
		return &VertikalkaGenerator{guide: guide}, nil
	default:
		return nil, fmt.Errorf("unknown pattern type: %s", patternType)
	}
}

// PatternFileName returns the output filename for a palette-based generation job.
func PatternFileName(cfg *config.Config, camo config.CamoColors, index int) string {
	colorCodes := make([]string, len(camo.Colors))
	for i, hex := range camo.Colors {
		colorCodes[i] = strings.TrimPrefix(hex, "#")
	}
	return fmt.Sprintf(
		"gocamo_%03d_%s_%s_%s_%sw%dx%d.png",
		index,
		sanitizeName(camo.Name),
		joinColorCodes(colorCodes),
		cfg.PatternType,
		cfg.EffectTag(),
		cfg.Width,
		cfg.Height,
	)
}

// maxNamedColors keeps file names below the 255-byte limit of most systems.
const maxNamedColors = 12

func joinColorCodes(codes []string) string {
	if extra := len(codes) - maxNamedColors; extra > 0 {
		return fmt.Sprintf("%s_plus%d", strings.Join(codes[:maxNamedColors], "_"), extra)
	}
	return strings.Join(codes, "_")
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
// camouflage pattern using those colors, in the style named by cfg.Style if there is one.
//
// Parameters:
//   - ctx: Context for cancellation and timeout control
//   - cfg: Configuration containing dimensions, k-value for clustering, and visual effects settings
//   - imagePath: Path to the input image file to analyze for color extraction
//   - index: Sequential number for the generated pattern (used in filename)
//   - outputPath: Directory path where the generated image will be saved
//
// The generated filename includes the source image name, index, extracted color codes, style,
// k-value used for clustering, and final dimensions.
//
// Returns an error if the image cannot be loaded, pattern generation fails, or file saving fails.
func GenerateFromImage(ctx context.Context, cfg *config.Config, imagePath string, index int, outputPath string) error {
	gen := &ImageGenerator{InputFile: imagePath}

	img, mainColors, err := gen.Generate(ctx, cfg, nil)
	if err != nil {
		return fmt.Errorf("error generating pattern from image %s: %w", imagePath, err)
	}

	fileName := imageFileName(cfg, imagePath, index, mainColors)
	filePath := filepath.Join(outputPath, fileName)

	if err := saveImageToFile(img, filePath, cfg.ExistingFiles); err != nil {
		return fmt.Errorf("error saving image %s: %w", filePath, err)
	}

	return nil
}

func imageFileName(cfg *config.Config, imagePath string, index int, mainColors []color.RGBA) string {
	sorted := slices.Clone(mainColors)
	sortColors(sorted)
	codes := make([]string, len(sorted))
	for i, c := range sorted {
		codes[i] = fmt.Sprintf("%02x%02x%02x", c.R, c.G, c.B)
	}
	style := ""
	if cfg.Style != "" {
		style = cfg.Style + "_"
		if cfg.Guided {
			style += "guided_"
		}
	}
	return fmt.Sprintf("%s%s_%s%sk%d_w%dx%d.png",
		imageFilePrefix(imagePath, index), joinColorCodes(codes), style, cfg.EffectTag(), cfg.KValue, cfg.Width, cfg.Height)
}

func imageFilePrefix(imagePath string, index int) string {
	base := filepath.Base(imagePath)
	return fmt.Sprintf("gocamo_from_image_%s_%03d_", strings.TrimSuffix(base, filepath.Ext(base)), index)
}

// ExistingImageFile returns the path an image job would write to if a file is
// already there, or "" if the path is free. The name depends on the extracted
// colors, so the photo is only analyzed when a similarly named file exists.
func ExistingImageFile(ctx context.Context, cfg *config.Config, imagePath string, index int, outputPath string) (string, error) {
	entries, err := os.ReadDir(outputPath)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	} else if err != nil {
		return "", fmt.Errorf("error reading output directory: %w", err)
	}
	prefix := imageFilePrefix(imagePath, index)
	if !slices.ContainsFunc(entries, func(e os.DirEntry) bool { return strings.HasPrefix(e.Name(), prefix) }) {
		return "", nil
	}

	img, err := imagefile.Load(imagePath)
	if err != nil {
		return "", fmt.Errorf("error loading image: %w", err)
	}
	mainColors, err := extractColors(ctx, averageThumbnail(img, cfg.Width, cfg.Height), cfg.KValue)
	if err != nil {
		return "", fmt.Errorf("error extracting colors from image: %w", err)
	}
	name := imageFileName(cfg, imagePath, index, mainColors)
	if !slices.ContainsFunc(entries, func(e os.DirEntry) bool { return e.Name() == name }) {
		return "", nil
	}
	return filepath.Join(outputPath, name), nil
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
	if err := errors.Join(imagefile.Save(img, f), f.Close()); err != nil {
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
