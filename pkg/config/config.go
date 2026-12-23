package config

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/bradsec/gocamo/internal/utils"
)

const (
	MaxDimension   = 8192
	MaxImagePixels = 32 * 1024 * 1024
	MaxKValue      = 256
)

// Config holds all configuration parameters for camouflage pattern generation.
// It includes image dimensions, pattern settings, file paths, and generation options.
type Config struct {
	Width         int
	Height        int
	BasePixelSize int
	JSONFile      string
	OutputDir     string
	ColorsString  string
	Cores         int
	AddEdge       bool
	AddNoise      bool
	PatternType   string
	ImageDir      string
	KValue        int
	RatiosString  string
	ColorRatios   []float64
	ExistingFiles string
	Style         string // pattern type used to draw image-based patterns
	Effects       string // comma-separated names from EffectNames
	EffectLevel   string // light, medium or heavy; empty means medium
	Guided        bool   // let the photo steer color placement in styled patterns
}

// CamoColors represents a named color palette for camouflage pattern generation.
// It contains a descriptive name and a list of hex color codes to be used in the pattern.
type CamoColors struct {
	Name   string   `json:"name"`
	Colors []string `json:"colors"`
}

// EffectNames lists the material effects in the order they are applied.
var EffectNames = []string{"fabric", "worn", "scratch", "dirt"}

// EffectList returns the chosen material effects in the order to apply them,
// each at most once.
func (cfg *Config) EffectList() ([]string, error) {
	chosen := make(map[string]bool)
	for name := range strings.SplitSeq(cfg.Effects, ",") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if !slices.Contains(EffectNames, name) {
			return nil, fmt.Errorf("invalid effect: %s (must be one or more of %s)", name, strings.Join(EffectNames, ", "))
		}
		chosen[name] = true
	}
	return slices.DeleteFunc(slices.Clone(EffectNames), func(name string) bool { return !chosen[name] }), nil
}

// EffectTag names the active effects for use in a file name, so versions with
// different effects do not collide. It is empty or ends in an underscore.
func (cfg *Config) EffectTag() string {
	var tag strings.Builder
	if cfg.AddNoise {
		tag.WriteString("noise_")
	}
	if cfg.AddEdge {
		tag.WriteString("edge_")
	}
	effects, err := cfg.EffectList()
	if err != nil || len(effects) == 0 {
		return tag.String() // ValidateResources reports bad names
	}
	tag.WriteString(strings.Join(effects, "_") + "_")
	if cfg.EffectLevel == "light" || cfg.EffectLevel == "heavy" {
		tag.WriteString(cfg.EffectLevel + "_")
	}
	return tag.String()
}

func (cfg *Config) validateStyle() error {
	if cfg.Style == "" {
		if cfg.Guided {
			return fmt.Errorf("-guided needs a -style")
		}
		return nil
	}
	if cfg.PatternType != "image" {
		return fmt.Errorf("-style only applies to image-based camouflage: add -t image")
	}
	if cfg.Style != "all" && !slices.Contains(PatternTypes, cfg.Style) {
		return fmt.Errorf("invalid style: %s (must be one of %s, or 'all')", cfg.Style, strings.Join(PatternTypes, ", "))
	}
	if cfg.KValue < 2 {
		return fmt.Errorf("-style needs at least 2 colors, got -k %d", cfg.KValue)
	}
	return nil
}

// ValidateResources rejects configurations that can cause excessive memory or
// CPU consumption before generation starts.
func (cfg *Config) ValidateResources() error {
	if cfg.Width < 1 || cfg.Height < 1 {
		return fmt.Errorf("image dimensions must be positive, got %dx%d", cfg.Width, cfg.Height)
	}
	if cfg.Width > MaxDimension || cfg.Height > MaxDimension {
		return fmt.Errorf("image dimensions %dx%d exceed the maximum side length of %d", cfg.Width, cfg.Height, MaxDimension)
	}
	if cfg.Width > MaxImagePixels/cfg.Height {
		return fmt.Errorf("image dimensions %dx%d exceed the maximum of %d pixels", cfg.Width, cfg.Height, MaxImagePixels)
	}
	if cfg.PatternType == "image" && (cfg.KValue < 1 || cfg.KValue > MaxKValue) {
		return fmt.Errorf("color count must be between 1 and %d, got %d", MaxKValue, cfg.KValue)
	}
	if err := cfg.validateStyle(); err != nil {
		return err
	}
	effects, err := cfg.EffectList()
	if err != nil {
		return err
	}
	switch cfg.EffectLevel {
	case "", "medium":
	case "light", "heavy":
		if len(effects) == 0 {
			return fmt.Errorf("-effect-level needs an -effect")
		}
	default:
		return fmt.Errorf("invalid effect level: %s (must be light, medium, or heavy)", cfg.EffectLevel)
	}
	switch cfg.ExistingFiles {
	case "", "error", "ask", "overwrite", "skip":
	default:
		return fmt.Errorf("existing-file policy must be error, ask, overwrite, or skip, got %q", cfg.ExistingFiles)
	}
	return nil
}

// PatternTypes lists the canonical generator names in their conventional order.
var PatternTypes = []string{"woodland", "multicam", "blocks", "blob", "marpat", "fleck", "leaf",
	"tigerstripe", "dpm", "m90", "frogskin", "chocolatechip", "vertikalka",
}

// SetColorRatios sets the color ratios for this configuration based on the number of colors.
// This should be called after colors are determined but before pattern generation.
func (cfg *Config) SetColorRatios(numColors int) error {
	ratios, err := parseColorRatios(cfg.RatiosString, numColors)
	if err != nil {
		return fmt.Errorf("error parsing color ratios: %w", err)
	}
	cfg.ColorRatios = ratios
	return nil
}

// AdjustBasePixelSize calculates the optimal base pixel size that divides evenly into both width and height.
// It finds the divisor closest to the requested BasePixelSize to maintain the user's intended scale while
// ensuring perfect fit without transparent borders.
//
// The function prioritizes larger divisors (closer to the original) when there are ties, and ensures
// the result is always at least 1.
func (cfg *Config) AdjustBasePixelSize() int {
	if cfg.BasePixelSize <= 0 {
		cfg.BasePixelSize = 4 // Set default if invalid
	}

	if cfg.Width <= 0 || cfg.Height <= 0 {
		return cfg.BasePixelSize // Return original if dimensions are invalid
	}

	// If the current base pixel size already fits perfectly, use it
	if cfg.Width%cfg.BasePixelSize == 0 && cfg.Height%cfg.BasePixelSize == 0 {
		return cfg.BasePixelSize
	}

	// Find all common divisors of width and height
	commonDivisors := findCommonDivisors(cfg.Width, cfg.Height)

	// Find the divisor closest to the requested BasePixelSize
	bestDivisor := 1
	minDifference := abs(cfg.BasePixelSize - 1)

	for _, divisor := range commonDivisors {
		difference := abs(cfg.BasePixelSize - divisor)
		if difference < minDifference || (difference == minDifference && divisor > bestDivisor) {
			bestDivisor = divisor
			minDifference = difference
		}
	}

	return bestDivisor
}

// findCommonDivisors returns all common divisors of two positive integers, sorted in ascending order.
func findCommonDivisors(a, b int) []int {
	if a <= 0 || b <= 0 {
		return []int{1}
	}

	// Find GCD using Euclidean algorithm
	gcd := func(x, y int) int {
		for y != 0 {
			x, y = y, x%y
		}
		return x
	}

	commonGCD := gcd(a, b)

	// Find all divisors of the GCD
	var divisors []int
	for i := 1; i*i <= commonGCD; i++ {
		if commonGCD%i == 0 {
			divisors = append(divisors, i)
			if i != commonGCD/i {
				divisors = append(divisors, commonGCD/i)
			}
		}
	}

	// Sort divisors in ascending order
	slices.Sort(divisors)

	return divisors
}

// abs returns the absolute value of an integer
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func validateHexColor(hex string) error {
	original := hex
	hex = utils.StripHash(strings.TrimSpace(hex))

	// Check if original had spaces (after stripping hash)
	stripped := utils.StripHash(original)
	if stripped != strings.TrimSpace(stripped) {
		return fmt.Errorf("invalid hex color with spaces: %s", original)
	}

	if len(hex) != 3 && len(hex) != 6 {
		return fmt.Errorf("invalid hex color length: %s (should be 6 characters or 3 for short form)", hex)
	}
	for _, c := range hex {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return fmt.Errorf("invalid hex color character in %s", hex)
		}
	}
	return nil
}

func cleanColorString(colors string) (string, error) {
	// Split before trimming so internal whitespace remains invalid.
	parts := strings.Split(colors, ",")
	// Filter out empty strings and validate format
	var cleaned []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			// Validate hex color format
			if err := validateHexColor(p); err != nil {
				return "", fmt.Errorf("invalid color %s: %v", p, err)
			}
			cleaned = append(cleaned, p)
		}
	}

	// Check minimum number of colors
	if len(cleaned) < 2 {
		return "", fmt.Errorf("at least 2 colors are required, got %d", len(cleaned))
	}

	return strings.Join(cleaned, ","), nil
}

func parseColorRatios(ratiosString string, numColors int) ([]float64, error) {
	if ratiosString == "" || ratiosString == "equal" {
		ratios := make([]float64, numColors)
		for i := range numColors {
			ratios[i] = 1.0 / float64(numColors)
		}
		return ratios, nil
	}

	if ratiosString == "random" {
		// Generate random ratios (simple integers between 1-5)
		ratios := make([]float64, numColors)
		sum := 0.0
		for i := 0; i < numColors; i++ {
			// Random integer between 1 and 5 for simplicity
			randomInt := 1 + rand.IntN(5)
			ratios[i] = float64(randomInt)
			sum += ratios[i]
		}
		// Normalize to sum to 1.0
		for i := 0; i < numColors; i++ {
			ratios[i] /= sum
		}
		return ratios, nil
	}

	if ratiosString == "milspec" {
		milspecBase := []float64{0.45, 0.30, 0.15, 0.10}
		ratios := make([]float64, numColors)
		sum := 0.0
		for i := 0; i < numColors; i++ {
			ratios[i] = milspecBase[i%len(milspecBase)]
			sum += ratios[i]
		}
		for i := range ratios {
			ratios[i] /= sum
		}
		return ratios, nil
	}

	// Parse custom ratios (expect simple integers like "2,1,3")
	parts := strings.Split(strings.ReplaceAll(ratiosString, " ", ""), ",")
	if len(parts) == 0 {
		return nil, fmt.Errorf("no ratio values provided")
	}

	// Parse the provided ratios first
	parsedRatios := make([]float64, len(parts))
	for i, part := range parts {
		if part == "" {
			return nil, fmt.Errorf("empty ratio value at position %d", i+1)
		}

		// Parse as integer for simplicity
		intRatio, err := strconv.Atoi(part)
		if err != nil {
			return nil, fmt.Errorf("invalid ratio value '%s' at position %d: must be a positive integer", part, i+1)
		}

		if intRatio < 0 {
			return nil, fmt.Errorf("ratio value cannot be negative: %d at position %d", intRatio, i+1)
		}

		if intRatio == 0 {
			return nil, fmt.Errorf("ratio value cannot be zero: use a positive integer at position %d", i+1)
		}

		parsedRatios[i] = float64(intRatio)
	}

	// Create ratios array for all colors, cycling through provided ratios
	ratios := make([]float64, numColors)
	sum := 0.0

	for i := 0; i < numColors; i++ {
		// Cycle through the provided ratios
		ratioIndex := i % len(parsedRatios)
		ratios[i] = parsedRatios[ratioIndex]
		sum += ratios[i]
	}

	// Normalize ratios to sum to 1.0
	for i := 0; i < numColors; i++ {
		ratios[i] /= sum
	}

	return ratios, nil
}

const usageHeader = `Usage: gocamo [options]

Colors come from one of:
  -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a"   a list of hex colors
  -j colors.json                         a file of color palettes
  -t image                               the photos in the -i directory

Examples:
  gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t leaf -w 900 -h 900
  gocamo -j colors.json -t all
  gocamo -t image -style woodland -guided
  gocamo -j colors.json -effect worn,scratch

Options (-h sets the height, use -help for this text):
`

// registerFlags defines the command-line options. The README repeats this help
// text, and a test keeps the two the same.
func registerFlags(fs *flag.FlagSet, cfg *Config) {
	types := strings.Join(PatternTypes[:8], ", ") + ",\n" + strings.Join(PatternTypes[8:], ", ")
	fs.IntVar(&cfg.Width, "w", 1500, "Image width in pixels")
	fs.IntVar(&cfg.Height, "h", 1500, "Image height in pixels")
	fs.IntVar(&cfg.BasePixelSize, "b", 4, "Pattern scale in pixels: higher values draw larger shapes.\nAdjusted to divide evenly into the width and height")
	fs.StringVar(&cfg.JSONFile, "j", "", "Use every color palette in a JSON `file`")
	fs.StringVar(&cfg.OutputDir, "o", "output", "Output `directory` for generated images")
	fs.StringVar(&cfg.ColorsString, "c", "", "Use a comma-separated list of 2 or more hex `colors`")
	fs.IntVar(&cfg.Cores, "cores", runtime.NumCPU(), "Number of CPU cores to use, up to all available")
	fs.BoolVar(&cfg.AddEdge, "edge", false, "Add edge details to the pattern (larger files)")
	fs.BoolVar(&cfg.AddNoise, "noise", false, "Add noise to the pattern (larger files)")
	fs.StringVar(&cfg.PatternType, "t", "woodland", "Pattern `type`: "+types+", all, or image")
	fs.StringVar(&cfg.ImageDir, "i", "input", "Input `directory` of JPEG and PNG photos. Setting it implies -t image")
	fs.IntVar(&cfg.KValue, "k", 4, "Number of main colors to take from each photo, 1 to 256 (-t image only)")
	fs.StringVar(&cfg.RatiosString, "r", "", "Color `ratios` in palette order: equal, random, milspec (45/30/15/10%), or integers like 2,1,3.\nDefault: the pattern's own balance, or the photo's balance with -style")
	fs.StringVar(&cfg.ExistingFiles, "existing", "error", "What to do when an output file exists: error, ask, overwrite, or skip")
	fs.StringVar(&cfg.Style, "style", "", "Draw each photo's colors in the `style` of a pattern type:\n"+types+", or all (-t image only)")
	fs.StringVar(&cfg.Effects, "effect", "", "Material `effects`, one or more separated by commas: fabric, worn, scratch, dirt (larger files)")
	fs.StringVar(&cfg.EffectLevel, "effect-level", "medium", "Strength `level` of every -effect: light, medium, or heavy")
	fs.BoolVar(&cfg.Guided, "guided", false, "Let the photo steer where each color goes (-style only)")

	fs.Usage = func() {
		// Nothing useful can be done if printing the help itself fails.
		_, _ = fmt.Fprint(fs.Output(), usageHeader)
		fs.PrintDefaults()
	}
}

// ParseFlags parses command-line arguments and returns a validated configuration.
// It defines and processes all command-line flags for the gocamo application,
// providing default values and validation for user inputs. The function handles
// configuration for image dimensions, pattern generation settings, file paths,
// and processing options.
//
// The function performs validation on several parameters:
//   - CPU core count (clamped to available cores)
//   - Image dimensions (minimum value enforcement)
//   - Base pixel size validation
//   - Color string format validation and cleanup
//   - Automatic pattern type detection based on input flags
//
// Special behaviors:
//   - Using the -i flag automatically sets pattern type to "image"
//   - Color strings are cleaned and validated for proper hex format
//   - Invalid configurations cause the program to exit with an error message
//
// Returns a pointer to a Config struct containing all parsed and validated settings.
// The program will exit with status 1 if critical validation errors occur.
func ParseFlags() *Config {
	cfg := &Config{}

	registerFlags(flag.CommandLine, cfg)
	flag.Parse()

	// Validate cores
	if cfg.Cores < 1 {
		cfg.Cores = 1
	} else if cfg.Cores > runtime.NumCPU() {
		cfg.Cores = runtime.NumCPU()
	}

	// Validate dimensions
	if cfg.Width < 1 {
		cfg.Width = 1500 // default
	}
	if cfg.Height < 1 {
		cfg.Height = 1500 // default
	}
	if cfg.BasePixelSize < 1 {
		cfg.BasePixelSize = 4 // default
	}

	// If -i flag is used, set pattern type to "image"
	if isFlagPassed("i") {
		cfg.PatternType = "image"
	}

	// Clean and validate the colors string if provided
	if cfg.ColorsString != "" {
		cleaned, err := cleanColorString(cfg.ColorsString)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		cfg.ColorsString = cleaned
	}

	return cfg
}

// Helper function to check if a flag was explicitly passed
func isFlagPassed(name string) bool {
	found := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == name {
			found = true
		}
	})
	return found
}
