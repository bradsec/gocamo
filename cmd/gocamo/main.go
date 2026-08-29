package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/bradsec/gocamo/internal/utils"
	"github.com/bradsec/gocamo/internal/worker"
	"github.com/bradsec/gocamo/pkg/config"
)

const (
	maxJSONFileBytes = 4 * 1024 * 1024
	maxJSONPalettes  = 10_000
	maxPaletteColors = 256
	maxWorkerPixels  = 32 * 1024 * 1024
)

func main() {
	cfg := config.ParseFlags()

	utils.PrintBanner()

	if err := run(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(cfg *config.Config) error {
	startTime := time.Now()
	if err := cfg.ValidateResources(); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}
	workerCount := effectiveWorkerCount(cfg)

	outputAbsPath, err := filepath.Abs(cfg.OutputDir)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	if err := os.MkdirAll(outputAbsPath, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	var camoList []config.CamoColors
	var imagePaths []string

	if cfg.ColorsString != "" && strings.TrimSpace(cfg.ColorsString) == "" {
		return fmt.Errorf("no valid colors provided in color string")
	}

	// Handle input type and validation
	switch cfg.PatternType {
	case "image":
		imagePaths, err = utils.GetImageFiles(cfg.ImageDir)
		if err != nil {
			return fmt.Errorf("failed to get image files: %w", err)
		}
		if len(imagePaths) == 0 {
			return fmt.Errorf("no image files found in directory: %s", cfg.ImageDir)
		}
	case "woodland", "multicam", "blocks", "blob", "marpat", "fleck":
		if cfg.ColorsString != "" {
			colors := strings.Split(cfg.ColorsString, ",")
			camoList = append(camoList, config.CamoColors{Name: "custom", Colors: colors})
		} else if cfg.JSONFile != "" {
			camoList, err = loadCamoColors(cfg.JSONFile)
			if err != nil {
				return err
			}
		} else {
			return fmt.Errorf("no input specified. Use -c for colors, -j for JSON file, or -i for image directory")
		}
	case "all":
		if cfg.ColorsString != "" {
			colors := strings.Split(cfg.ColorsString, ",")
			camoList = append(camoList, config.CamoColors{Name: "custom", Colors: colors})
		} else if cfg.JSONFile != "" {
			camoList, err = loadCamoColors(cfg.JSONFile)
			if err != nil {
				return err
			}
		} else {
			return fmt.Errorf("no input specified. Use -c for colors, -j for JSON file, or -i for image directory")
		}
	default:
		return fmt.Errorf("invalid pattern type: %s (must be one of %s, 'all', or 'image')",
			cfg.PatternType, strings.Join(config.PatternTypes, ", "))
	}

	// Print configuration information
	fmt.Printf("Generating patterns with dimensions %dx%d, base pixel size %d\n", cfg.Width, cfg.Height, cfg.BasePixelSize)
	if cfg.PatternType == "image" {
		fmt.Printf("Processing %d images using %d CPU cores\n", len(imagePaths), workerCount)
	} else {
		fmt.Printf("Processing %d color palette(s) using %d CPU cores\n", len(camoList), workerCount)
	}
	fmt.Printf("Pattern type: %s\n", cfg.PatternType)
	fmt.Printf("Add edge details: %v, Add noise: %v\n", cfg.AddEdge, cfg.AddNoise)
	fmt.Printf("Output path: %s\n\n", outputAbsPath)

	// Set up worker pools and channels
	var totalJobs int
	if cfg.PatternType == "all" {
		totalJobs = len(camoList) * len(config.PatternTypes) // every pattern type for each color palette
	} else {
		totalJobs = max(len(camoList), len(imagePaths))
	}

	jobs := make(chan worker.Job, totalJobs)
	results := make(chan error, totalJobs)
	progressDone := make(chan error)
	var wg sync.WaitGroup

	// Start worker pool
	for w := 1; w <= workerCount; w++ {
		wg.Add(1)
		go worker.Work(jobs, results, &wg)
	}

	// Start progress tracking
	go utils.TrackProgressErrors(results, totalJobs, progressDone)

	// Queue jobs based on pattern type
	if cfg.PatternType == "image" {
		for i, imagePath := range imagePaths {
			jobs <- worker.Job{
				ImagePath:  imagePath,
				Index:      i,
				Config:     cfg,
				OutputPath: outputAbsPath,
			}
		}
	} else if cfg.PatternType == "all" {
		// Generate every pattern type for each color palette
		patternTypes := config.PatternTypes
		jobIndex := 0
		for _, camo := range camoList {
			for _, patType := range patternTypes {
				// Create a copy of the config with the specific pattern type
				configCopy := *cfg
				configCopy.PatternType = patType

				jobs <- worker.Job{
					Camo:       camo,
					Index:      jobIndex,
					Config:     &configCopy,
					OutputPath: outputAbsPath,
				}
				jobIndex++
			}
		}
	} else {
		for i, camo := range camoList {
			jobs <- worker.Job{
				Camo:       camo,
				Index:      i,
				Config:     cfg,
				OutputPath: outputAbsPath,
			}
		}
	}
	close(jobs)

	// Wait for all jobs to complete
	wg.Wait()
	close(results)
	jobErr := <-progressDone

	duration := time.Since(startTime)
	fmt.Printf("\nRuntime %.2f seconds.\n", duration.Seconds())

	if jobErr != nil {
		return fmt.Errorf("pattern generation failed: %w", jobErr)
	}
	return nil
}

func effectiveWorkerCount(cfg *config.Config) int {
	pixels := cfg.Width * cfg.Height
	memoryBound := max(1, maxWorkerPixels/pixels)
	return min(max(1, cfg.Cores), memoryBound)
}

func loadCamoColors(path string) (camoList []config.CamoColors, err error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open JSON file: %w", err)
	}
	defer func() {
		err = errors.Join(err, file.Close())
	}()

	info, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("failed to stat JSON file: %w", err)
	}
	if info.Size() > maxJSONFileBytes {
		return nil, fmt.Errorf("JSON file is %d bytes, maximum is %d", info.Size(), maxJSONFileBytes)
	}

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&camoList); err != nil {
		return nil, fmt.Errorf("failed to decode JSON: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, fmt.Errorf("failed to decode JSON: multiple JSON values are not allowed")
		}
		return nil, fmt.Errorf("failed to decode JSON: trailing data: %w", err)
	}
	if len(camoList) == 0 {
		return nil, fmt.Errorf("no color palettes found in JSON file")
	}
	if len(camoList) > maxJSONPalettes {
		return nil, fmt.Errorf("JSON contains %d palettes, maximum is %d", len(camoList), maxJSONPalettes)
	}
	for i, camo := range camoList {
		if len(camo.Colors) > maxPaletteColors {
			return nil, fmt.Errorf("palette %d contains %d colors, maximum is %d", i, len(camo.Colors), maxPaletteColors)
		}
	}
	return camoList, nil
}
