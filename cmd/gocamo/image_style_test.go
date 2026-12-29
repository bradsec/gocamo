package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bradsec/gocamo/internal/config"
)

func TestRun_ImageStylesAndExistingFiles(t *testing.T) {
	photo, err := os.ReadFile("../../input/photo_jungle.jpg")
	if err != nil {
		t.Fatal(err)
	}
	in, out := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(in, "jungle.jpg"), photo, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		Width: 80, Height: 80, BasePixelSize: 4, Cores: 2, KValue: 4,
		PatternType: "image", ImageDir: in, OutputDir: out, Style: "all", Guided: true,
	}
	if err := run(&cfg); err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadDir(out)
	if err != nil || len(files) != len(config.PatternTypes) {
		t.Fatalf("got %d files, %v, want one per style", len(files), err)
	}

	if err := run(&cfg); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Errorf("second run error = %v, want an existing-file error", err)
	}

	jobs := buildJobs(&cfg, nil, []string{filepath.Join(in, "jungle.jpg")}, out)
	for i := range jobs {
		jobs[i].Config.ExistingFiles = "ask"
	}
	kept, err := resolveExistingJobs(jobs, strings.NewReader("y\nna\n"), io.Discard)
	if err != nil || len(kept) != 1 || kept[0].Config.ExistingFiles != "overwrite" {
		t.Errorf("ask kept %d jobs, %v, want only the first, overwritten", len(kept), err)
	}
}
