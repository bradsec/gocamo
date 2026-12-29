package utils

import (
	"os"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestBanner(t *testing.T) {
	t.Setenv("TERM", "xterm")
	t.Setenv("NO_COLOR", "")
	plain := banner(true)
	if strings.Contains(plain, "\x1b") || !strings.HasPrefix(plain, "\n  █") || !strings.HasSuffix(plain, "\n\n "+buildVersion()+"\n\n") || strings.Count(plain, "\n\n") != 3 {
		t.Fatal("unexpected plain banner", plain)
	}
	for line := range strings.Lines(plain) {
		line = strings.TrimSuffix(line, "\n")
		if utf8.RuneCountInString(line) > 40 || strings.HasSuffix(line, " ") {
			t.Errorf("bad spacing in %q", line)
		}
	}
	if err := os.Unsetenv("NO_COLOR"); err != nil {
		t.Fatal(err)
	}
	ansi := regexp.MustCompile("\x1b\\[[0-9;]+m")
	both := regexp.MustCompile("\x1b\\[3[0-9;]+;4[238][0-9;]*m▀+")
	for _, tc := range []struct{ term, col, fg, bg string }{
		{"xterm", "", "32", "43"},
		{"xterm-256color", "", "38;5;101", "48;5;94"},
		{"xterm", "truecolor", "38;2;125;143;85", "48;2;115;90;60"},
		{"xterm", "24bit", "38;2;125;143;85", "48;2;115;90;60"},
	} {
		t.Setenv("TERM", tc.term)
		t.Setenv("COLORTERM", tc.col)
		got := banner(true)
		normalized := both.ReplaceAllStringFunc(got, func(run string) string { return strings.ReplaceAll(run, "▀", "█") })
		if !strings.Contains(got, "\x1b["+tc.fg+"m██████") || !strings.Contains(got, ";"+tc.bg+"m") || ansi.ReplaceAllString(normalized, "") != plain || banner(false) != plain {
			t.Errorf("unexpected banner for %v", tc)
		}
	}
	t.Setenv("TERM", "dumb")
	if banner(true) != plain {
		t.Error("dumb terminal received color")
	}
}
