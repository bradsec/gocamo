package config

import (
	"bytes"
	"flag"
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestReadmeMatchesUsage fails when the help text changes without the README.
// To update the README, paste in the output of gocamo -help.
func TestReadmeMatchesUsage(t *testing.T) {
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	var usage bytes.Buffer
	fs := flag.NewFlagSet("gocamo", flag.ContinueOnError)
	fs.SetOutput(&usage)
	registerFlags(fs, &Config{})
	fs.Usage()

	// The default core count depends on the machine.
	cores := regexp.MustCompile(`(up to all available) \(default \d+\)`)
	want := cores.ReplaceAllString(strings.TrimSpace(usage.String()), "$1")
	if !strings.Contains(string(readme), "```\n"+want+"\n```") {
		t.Errorf("README.md does not contain the current help text:\n%s", want)
	}

	for _, name := range PatternTypes {
		for _, option := range []string{"t", "style"} {
			if !strings.Contains(fs.Lookup(option).Usage, name) {
				t.Errorf("-%s help does not mention %s", option, name)
			}
		}
	}
}
