package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bradsec/gocamo/internal/generator"
	"github.com/bradsec/gocamo/pkg/config"
)

func TestRun_InvalidPatternType(t *testing.T) {
	cfg := &config.Config{
		Width:         100,
		Height:        100,
		BasePixelSize: 4,
		OutputDir:     t.TempDir(),
		PatternType:   "invalid",
		Cores:         1,
	}

	err := run(cfg)
	if err == nil {
		t.Error("expected error for invalid pattern type, got nil")
	}
	if !strings.Contains(err.Error(), "invalid pattern type") {
		t.Errorf("expected error about invalid pattern type, got: %v", err)
	}
}

func TestRun_EmptyColorsString(t *testing.T) {
	cfg := &config.Config{
		Width:         100,
		Height:        100,
		BasePixelSize: 4,
		OutputDir:     t.TempDir(),
		PatternType:   "blocks",
		ColorsString:  "   ",
		Cores:         1,
	}

	err := run(cfg)
	if err == nil {
		t.Error("expected error for empty colors string, got nil")
	}
	if !strings.Contains(err.Error(), "no valid colors provided") {
		t.Errorf("expected error about no valid colors, got: %v", err)
	}
}

func TestRun_NoInputSpecified(t *testing.T) {
	cfg := &config.Config{
		Width:         100,
		Height:        100,
		BasePixelSize: 4,
		OutputDir:     t.TempDir(),
		PatternType:   "blocks",
		Cores:         1,
	}

	err := run(cfg)
	if err == nil {
		t.Error("expected error for no input specified, got nil")
	}
	if !strings.Contains(err.Error(), "no input specified") {
		t.Errorf("expected error about no input specified, got: %v", err)
	}
}

func TestRun_InvalidOutputDirectory(t *testing.T) {
	// Create a test that tries to write to an invalid directory
	invalidPath := "/invalid/path/that/does/not/exist"
	if os.Getuid() == 0 { // Skip on root user as they might have broader permissions
		t.Skip("Skipping test as root user")
	}

	cfg := &config.Config{
		Width:         100,
		Height:        100,
		BasePixelSize: 4,
		OutputDir:     invalidPath,
		PatternType:   "blocks",
		ColorsString:  "ff0000,00ff00",
		Cores:         1,
	}

	err := run(cfg)
	if err == nil {
		t.Error("expected error for invalid output directory, got nil")
	}
}

func TestRun_ImageDirectoryNotFound(t *testing.T) {
	cfg := &config.Config{
		Width:         100,
		Height:        100,
		BasePixelSize: 4,
		OutputDir:     t.TempDir(),
		PatternType:   "image",
		ImageDir:      "/nonexistent/directory",
		KValue:        4,
		Cores:         1,
	}

	err := run(cfg)
	if err == nil {
		t.Error("expected error for nonexistent image directory, got nil")
	}
	if !strings.Contains(err.Error(), "failed to get image files") {
		t.Errorf("expected error about failed to get image files, got: %v", err)
	}
}

func TestRun_EmptyImageDirectory(t *testing.T) {
	// Create empty temp directory
	emptyDir := t.TempDir()

	cfg := &config.Config{
		Width:         100,
		Height:        100,
		BasePixelSize: 4,
		OutputDir:     t.TempDir(),
		PatternType:   "image",
		ImageDir:      emptyDir,
		KValue:        4,
		Cores:         1,
	}

	err := run(cfg)
	if err == nil {
		t.Error("expected error for empty image directory, got nil")
	}
	if !strings.Contains(err.Error(), "no image files found") {
		t.Errorf("expected error about no image files found, got: %v", err)
	}
}

func TestRun_ValidBlocksPatternWithColors(t *testing.T) {
	outputDir := t.TempDir()
	cfg := &config.Config{
		Width:         100,
		Height:        100,
		BasePixelSize: 4,
		OutputDir:     outputDir,
		PatternType:   "blocks",
		ColorsString:  "ff0000,00ff00,0000ff",
		Cores:         1,
		AddEdge:       false,
		AddNoise:      false,
	}

	err := run(cfg)
	if err != nil {
		t.Errorf("unexpected error for valid blocks pattern: %v", err)
	}

	// Check if output file was created
	files, err := os.ReadDir(outputDir)
	if err != nil {
		t.Fatalf("failed to read output directory: %v", err)
	}
	if len(files) == 0 {
		t.Error("no output files were created")
	}

	// Check if the filename contains expected elements
	found := false
	for _, file := range files {
		if strings.Contains(file.Name(), "gocamo_") && strings.HasSuffix(file.Name(), ".png") {
			found = true
			break
		}
	}
	if !found {
		t.Error("no PNG file with expected naming pattern was found")
	}
}

func TestRun_ValidBlobPatternWithJSON(t *testing.T) {
	outputDir := t.TempDir()

	// Create a test JSON file
	jsonContent := `[{"name": "test", "colors": ["#ff0000", "#00ff00", "#0000ff"]}]`
	jsonFile := filepath.Join(t.TempDir(), "test.json")
	err := os.WriteFile(jsonFile, []byte(jsonContent), 0644)
	if err != nil {
		t.Fatalf("failed to create test JSON file: %v", err)
	}

	cfg := &config.Config{
		Width:         100,
		Height:        100,
		BasePixelSize: 4,
		OutputDir:     outputDir,
		PatternType:   "blob",
		JSONFile:      jsonFile,
		Cores:         1,
		AddEdge:       false,
		AddNoise:      false,
	}

	err = run(cfg)
	if err != nil {
		t.Errorf("unexpected error for valid blob pattern: %v", err)
	}

	// Check if output file was created
	files, err := os.ReadDir(outputDir)
	if err != nil {
		t.Fatalf("failed to read output directory: %v", err)
	}
	if len(files) == 0 {
		t.Error("no output files were created")
	}
}

func TestRun_InvalidJSONFile(t *testing.T) {
	cfg := &config.Config{
		Width:         100,
		Height:        100,
		BasePixelSize: 4,
		OutputDir:     t.TempDir(),
		PatternType:   "blocks",
		JSONFile:      "/nonexistent/file.json",
		Cores:         1,
	}

	err := run(cfg)
	if err == nil {
		t.Error("expected error for nonexistent JSON file, got nil")
	}
	if !strings.Contains(err.Error(), "failed to open JSON file") {
		t.Errorf("expected error about failed to open JSON file, got: %v", err)
	}
}

func TestRun_InvalidJSONContent(t *testing.T) {
	// Create a test JSON file with invalid content
	jsonFile := filepath.Join(t.TempDir(), "invalid.json")
	err := os.WriteFile(jsonFile, []byte("invalid json content"), 0644)
	if err != nil {
		t.Fatalf("failed to create test JSON file: %v", err)
	}

	cfg := &config.Config{
		Width:         100,
		Height:        100,
		BasePixelSize: 4,
		OutputDir:     t.TempDir(),
		PatternType:   "blocks",
		JSONFile:      jsonFile,
		Cores:         1,
	}

	err = run(cfg)
	if err == nil {
		t.Error("expected error for invalid JSON content, got nil")
	}
	if !strings.Contains(err.Error(), "failed to decode JSON") {
		t.Errorf("expected error about failed to decode JSON, got: %v", err)
	}
}

func TestRun_EmptyJSONPalettes(t *testing.T) {
	// Create a test JSON file with empty array
	jsonFile := filepath.Join(t.TempDir(), "empty.json")
	err := os.WriteFile(jsonFile, []byte("[]"), 0644)
	if err != nil {
		t.Fatalf("failed to create test JSON file: %v", err)
	}

	cfg := &config.Config{
		Width:         100,
		Height:        100,
		BasePixelSize: 4,
		OutputDir:     t.TempDir(),
		PatternType:   "blocks",
		JSONFile:      jsonFile,
		Cores:         1,
	}

	err = run(cfg)
	if err == nil {
		t.Error("expected error for empty JSON palettes, got nil")
	}
	if !strings.Contains(err.Error(), "no color palettes found") {
		t.Errorf("expected error about no color palettes found, got: %v", err)
	}
}

func TestRun_ReturnsWorkerFailure(t *testing.T) {
	jsonFile := filepath.Join(t.TempDir(), "invalid-colors.json")
	if err := os.WriteFile(jsonFile, []byte(`[{"name":"invalid","colors":["not-a-color","#ffffff"]}]`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		Width:         32,
		Height:        32,
		BasePixelSize: 4,
		OutputDir:     t.TempDir(),
		PatternType:   "blocks",
		JSONFile:      jsonFile,
		Cores:         1,
	}

	err := run(cfg)
	if err == nil || !strings.Contains(err.Error(), "pattern generation failed") {
		t.Fatalf("run() error = %v, want worker failure", err)
	}
}

func TestRun_WithEdgeAndNoise(t *testing.T) {
	outputDir := t.TempDir()
	cfg := &config.Config{
		Width:         50, // Small size for faster test
		Height:        50,
		BasePixelSize: 4,
		OutputDir:     outputDir,
		PatternType:   "blocks",
		ColorsString:  "ff0000,00ff00",
		Cores:         1,
		AddEdge:       true,
		AddNoise:      true,
	}

	err := run(cfg)
	if err != nil {
		t.Errorf("unexpected error for pattern with edge and noise: %v", err)
	}

	// Check if output file was created
	files, err := os.ReadDir(outputDir)
	if err != nil {
		t.Fatalf("failed to read output directory: %v", err)
	}
	if len(files) == 0 {
		t.Error("no output files were created")
	}
}

// Test to ensure output directory is created successfully
func TestRun_CreatesOutputDirectory(t *testing.T) {
	tempDir := t.TempDir()
	outputDir := filepath.Join(tempDir, "new_output_dir")

	cfg := &config.Config{
		Width:         50,
		Height:        50,
		BasePixelSize: 4,
		OutputDir:     outputDir,
		PatternType:   "blocks",
		ColorsString:  "ff0000,00ff00",
		Cores:         1,
	}

	err := run(cfg)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Check if directory was created
	if _, err := os.Stat(outputDir); os.IsNotExist(err) {
		t.Error("output directory was not created")
	}
}

// Test timing to ensure reasonable performance
func TestRun_Performance(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping performance test in short mode")
	}

	outputDir := t.TempDir()
	cfg := &config.Config{
		Width:         200,
		Height:        200,
		BasePixelSize: 4,
		OutputDir:     outputDir,
		PatternType:   "blocks",
		ColorsString:  "ff0000,00ff00,0000ff",
		Cores:         1,
		AddEdge:       false,
		AddNoise:      false,
	}

	start := time.Now()
	err := run(cfg)
	duration := time.Since(start)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Reasonable performance expectation (adjust as needed)
	if duration > 10*time.Second {
		t.Errorf("run took too long: %v", duration)
	}
}

func TestLoadCamoColors_RejectsTrailingJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "colors.json")
	data := `[{"name":"first","colors":["#000000","#ffffff"]}] {"extra":true}`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := loadCamoColors(path); err == nil || !strings.Contains(err.Error(), "multiple JSON values") {
		t.Fatalf("loadCamoColors() error = %v, want multiple-values error", err)
	}
}

func TestLoadCamoColors_RejectsOversizedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "colors.json")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Truncate(maxJSONFileBytes + 1); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	if _, err := loadCamoColors(path); err == nil || !strings.Contains(err.Error(), "maximum") {
		t.Fatalf("loadCamoColors() error = %v, want file-size limit error", err)
	}
}

func TestResolveExistingJobs_AskYesAndNoToAll(t *testing.T) {
	tests := []struct {
		name       string
		response   string
		wantJobs   int
		wantPolicy string
	}{
		{name: "yes to all", response: "ya\n", wantJobs: 2, wantPolicy: "overwrite"},
		{name: "no to all", response: "na\n", wantJobs: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			cfg := &config.Config{Width: 32, Height: 32, PatternType: "blocks", ExistingFiles: "ask"}
			camo := config.CamoColors{Name: "existing", Colors: []string{"#000000", "#ffffff"}}
			jobs := buildJobs(cfg, []config.CamoColors{camo, camo}, nil, dir)
			for _, job := range jobs {
				path := filepath.Join(dir, generator.PatternFileName(job.Config, job.Camo, job.Index))
				if err := os.WriteFile(path, []byte("existing"), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			var output bytes.Buffer
			got, err := resolveExistingJobs(jobs, strings.NewReader(tt.response), &output)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != tt.wantJobs {
				t.Fatalf("resolveExistingJobs() returned %d jobs, want %d", len(got), tt.wantJobs)
			}
			for _, job := range got {
				if job.Config.ExistingFiles != tt.wantPolicy {
					t.Fatalf("existing policy = %q, want %q", job.Config.ExistingFiles, tt.wantPolicy)
				}
			}
		})
	}
}

func TestResolveExistingJobs_DefaultFailsPreflight(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.Config{Width: 32, Height: 32, PatternType: "blocks", ExistingFiles: "error"}
	camo := config.CamoColors{Name: "existing", Colors: []string{"#000000", "#ffffff"}}
	jobs := buildJobs(cfg, []config.CamoColors{camo}, nil, dir)
	path := filepath.Join(dir, generator.PatternFileName(jobs[0].Config, jobs[0].Camo, jobs[0].Index))
	if err := os.WriteFile(path, []byte("existing"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := resolveExistingJobs(jobs, strings.NewReader(""), io.Discard); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("resolveExistingJobs() error = %v, want existing-file error", err)
	}
}
