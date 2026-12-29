package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/bradsec/gocamo/internal/config"
	"github.com/bradsec/gocamo/internal/generator"
	"github.com/bradsec/gocamo/internal/imagefile"
	"github.com/bradsec/gocamo/internal/worker"
)

const (
	maxJSONFileBytes = 4 * 1024 * 1024
	maxJSONPalettes  = 10_000
	maxPaletteColors = 256
	maxWorkerPixels  = 32 * 1024 * 1024
)

func main() {
	cfg := config.ParseFlags()

	printBanner()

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

	if err := os.MkdirAll(outputAbsPath, 0o750); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	var camoList []config.CamoColors
	var imagePaths []string

	if cfg.ColorsString != "" && strings.TrimSpace(cfg.ColorsString) == "" {
		return fmt.Errorf("no valid colors provided in color string")
	}

	// Handle input type and validation
	switch {
	case cfg.PatternType == "image":
		imagePaths, err = imagefile.List(cfg.ImageDir)
		if err != nil {
			return fmt.Errorf("failed to get image files: %w", err)
		}
		if len(imagePaths) == 0 {
			return fmt.Errorf("no image files found in directory: %s", cfg.ImageDir)
		}
	case cfg.PatternType == "all" || slices.Contains(config.PatternTypes, cfg.PatternType):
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
	if cfg.Style != "" {
		fmt.Printf("Style: %s, guided by photo: %v\n", cfg.Style, cfg.Guided)
	}
	if cfg.Effects != "" {
		fmt.Printf("Effects: %s, level: %s\n", cfg.Effects, cfg.EffectLevel)
	}
	fmt.Printf("Add edge details: %v, Add noise: %v\n", cfg.AddEdge, cfg.AddNoise)
	fmt.Printf("Output path: %s\n\n", outputAbsPath)

	pendingJobs := buildJobs(cfg, camoList, imagePaths, outputAbsPath)
	pendingJobs, err = resolveExistingJobs(pendingJobs, os.Stdin, os.Stdout)
	if err != nil {
		return err
	}
	if len(pendingJobs) == 0 {
		fmt.Println("No patterns to generate.")
		return nil
	}

	totalJobs := len(pendingJobs)
	jobs := make(chan worker.Job, totalJobs)
	results := make(chan error, totalJobs)
	progressDone := make(chan error)
	var wg sync.WaitGroup

	// Start worker pool
	for range workerCount {
		wg.Add(1)
		go worker.Work(jobs, results, &wg)
	}

	// Start progress tracking
	go func() { progressDone <- trackProgress(results, totalJobs) }()

	for _, job := range pendingJobs {
		jobs <- job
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

func buildJobs(cfg *config.Config, camoList []config.CamoColors, imagePaths []string, outputPath string) []worker.Job {
	jobs := make([]worker.Job, 0, max(len(camoList), len(imagePaths)))
	switch cfg.PatternType {
	case "image":
		styles := []string{cfg.Style}
		if cfg.Style == "all" {
			styles = config.PatternTypes
		}
		for i, imagePath := range imagePaths {
			for _, style := range styles {
				configCopy := *cfg
				configCopy.Style = style
				jobs = append(jobs, worker.Job{ImagePath: imagePath, Index: i, Config: &configCopy, OutputPath: outputPath})
			}
		}
	case "all":
		jobs = make([]worker.Job, 0, len(camoList)*len(config.PatternTypes))
		for _, camo := range camoList {
			for _, patternType := range config.PatternTypes {
				configCopy := *cfg
				configCopy.PatternType = patternType
				jobs = append(jobs, worker.Job{Camo: camo, Index: len(jobs), Config: &configCopy, OutputPath: outputPath})
			}
		}
	default:
		for i, camo := range camoList {
			configCopy := *cfg
			jobs = append(jobs, worker.Job{Camo: camo, Index: i, Config: &configCopy, OutputPath: outputPath})
		}
	}
	return jobs
}

func resolveExistingJobs(jobs []worker.Job, input io.Reader, output io.Writer) ([]worker.Job, error) {
	resolved := make([]worker.Job, 0, len(jobs))
	scanner := bufio.NewScanner(input)
	policy := ""
	for _, job := range jobs {
		path, err := existingOutput(job)
		if err != nil {
			return nil, err
		}
		if path == "" {
			resolved = append(resolved, job)
			continue
		}

		decision := job.Config.ExistingFiles
		if policy != "" {
			decision = policy
		}
		if decision == "" {
			decision = "error"
		}
		if decision == "ask" {
			var err error
			decision, policy, err = promptExistingFile(scanner, output, path)
			if err != nil {
				return nil, err
			}
		}

		switch decision {
		case "overwrite":
			job.Config.ExistingFiles = "overwrite"
			resolved = append(resolved, job)
		case "skip":
			if _, err := fmt.Fprintf(output, "Skipping existing file: %s\n", path); err != nil {
				return nil, fmt.Errorf("writing skip message: %w", err)
			}
		case "error":
			return nil, fmt.Errorf("output file already exists: %s (use -existing ask, overwrite, or skip)", path)
		default:
			return nil, fmt.Errorf("unsupported existing-file decision %q", decision)
		}
	}
	return resolved, nil
}

// existingOutput returns the path of the file a job would replace, or "" if
// there is none.
func existingOutput(job worker.Job) (string, error) {
	if job.ImagePath != "" {
		// Saving already replaces files under this policy, so skip the analysis.
		if job.Config.ExistingFiles == "overwrite" {
			return "", nil
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		path, err := generator.ExistingImageFile(ctx, job.Config, job.ImagePath, job.Index, job.OutputPath)
		if err != nil {
			return "", fmt.Errorf("checking output for %s: %w", job.ImagePath, err)
		}
		return path, nil
	}

	path := filepath.Join(job.OutputPath, generator.PatternFileName(job.Config, job.Camo, job.Index))
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		return "", nil
	} else if err != nil {
		return "", fmt.Errorf("checking output file %s: %w", path, err)
	}
	return path, nil
}

func promptExistingFile(scanner *bufio.Scanner, output io.Writer, path string) (decision, policy string, err error) {
	for {
		if _, err := fmt.Fprintf(output, "Output exists: %s\nOverwrite? [y]es, [ya] yes to all, [n]o, [na] no to all: ", path); err != nil {
			return "", "", fmt.Errorf("writing overwrite prompt: %w", err)
		}
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return "", "", fmt.Errorf("reading overwrite response: %w", err)
			}
			return "", "", fmt.Errorf("overwrite response required; use -existing overwrite or skip for non-interactive use")
		}
		switch strings.ToLower(strings.TrimSpace(scanner.Text())) {
		case "y", "yes":
			return "overwrite", "", nil
		case "ya":
			return "overwrite", "overwrite", nil
		case "n", "no":
			return "skip", "", nil
		case "na":
			return "skip", "skip", nil
		default:
			if _, err := fmt.Fprintln(output, "Please enter y, ya, n, or na."); err != nil {
				return "", "", fmt.Errorf("writing overwrite prompt: %w", err)
			}
		}
	}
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
