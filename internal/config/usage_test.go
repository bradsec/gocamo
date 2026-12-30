package config

import (
	"bytes"
	"flag"
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestCLIDocsMatchUsage fails when the help text changes without the CLI guide.
// To update the CLI guide, paste in the output of gocamo -help.
func TestCLIDocsMatchUsage(t *testing.T) {
	guide, err := os.ReadFile("../../docs/cli.md")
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
	if !strings.Contains(string(guide), "```\n"+want+"\n```") {
		t.Errorf("docs/cli.md does not contain the current help text:\n%s", want)
	}

	for _, name := range PatternTypes {
		for _, option := range []string{"t", "style"} {
			if !strings.Contains(fs.Lookup(option).Usage, name) {
				t.Errorf("-%s help does not mention %s", option, name)
			}
		}
	}
}
