package generator

import (
	"strings"
	"testing"

	"github.com/bradsec/gocamo/internal/config"
)

func TestPatternFileName_FitsFilesystemLimit(t *testing.T) {
	cfg := &config.Config{
		Width: 8192, Height: 4096, PatternType: "woodland", AddNoise: true, AddEdge: true,
		Effects: "fabric,worn,scratch,dirt", EffectLevel: "heavy",
	}
	camo := config.CamoColors{Name: strings.Repeat("n", 60), Colors: make([]string, 200)}
	for i := range camo.Colors {
		camo.Colors[i] = "#a1b2c3"
	}
	if name := PatternFileName(cfg, camo, 9999); len(name) > 255 {
		t.Errorf("file name has %d bytes, the limit is 255: %s", len(name), name)
	}
}
