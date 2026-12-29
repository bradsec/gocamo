package utils

import (
	"fmt"
	"os"
	"runtime/debug"
	"strings"
)

// artwork is the banner with one character per square: a dot is empty and a digit
// picks one of four shades. Every shade reads on black and on white terminals.
const artwork = `.000000..........
.000000..........
000.......311100.
000......20000000
220.2222.100..100
222.2221.333..000
221..000.031..000
222..003.333..000
.0000003.33333300
.0000000..333330.


.333330..............................
.333333..............................
033......330000..1111200000...222222.
033......0000000.11110002220.02220222
033..........000.111.000.000.022..223
111......3330000.030.000.000.000..022
111.....33333322.000.000.000.000..000
122.....333..322.000.001.333.000..000
.222222.22222222.011.110.333.33333000
.222230..2222221.000.001.333..000000.`

// buildVersion returns the version Go recorded in the binary, which comes from
// the git tag or the module version, or "dev" when there is none.
func buildVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return "dev"
	}
	return info.Main.Version
}

// PrintBanner prints the camouflage banner and the version, in color when
// standard output is a terminal.
func PrintBanner() {
	info, err := os.Stdout.Stat()
	fmt.Print(banner(err == nil && info.Mode()&os.ModeCharDevice != 0 && enableColor()))
}

func banner(terminal bool) string {
	_, noColor := os.LookupEnv("NO_COLOR")
	term, col := os.Getenv("TERM"), os.Getenv("COLORTERM")
	colored := terminal && !noColor && term != "dumb"
	// Prefix each shade with 3 for foreground or 4 for background.
	shades := [4]string{"2", "3", "2", "3"}
	switch {
	case col == "truecolor" || col == "24bit":
		shades = [4]string{"8;2;125;143;85", "8;2;168;138;88", "8;2;86;107;63", "8;2;115;90;60"}
	case strings.Contains(term, "256color"):
		shades = [4]string{"8;5;101", "8;5;137", "8;5;58", "8;5;94"}
	}
	var out strings.Builder
	out.WriteByte('\n')
	rows := strings.Split(artwork, "\n")
	for i := 0; i < len(rows); i += 2 {
		top, bottom := rows[i], rows[i+1]
		end := max(len(strings.TrimRight(top, ".")), len(strings.TrimRight(bottom, ".")))
		if end > 0 {
			out.WriteByte(' ')
		}
		active := ""
		for x := 0; x < end; x++ {
			a, b := top[x], bottom[x]
			glyph := '▀'
			code := ""
			switch {
			case a == '.' && b == '.':
				glyph = ' '
			case a == '.':
				glyph = '▄'
				a = b
			case b != '.' && (!colored || a == b):
				glyph = '█'
			}
			if colored && a != '.' {
				code = "3" + shades[a-'0']
				if b != '.' && a != b {
					code += ";4" + shades[b-'0']
				}
			}
			if active != code {
				if active != "" {
					out.WriteString("\x1b[0m")
				}
				if code != "" {
					out.WriteString("\x1b[" + code + "m")
				}
				active = code
			}
			out.WriteRune(glyph)
		}
		if active != "" {
			out.WriteString("\x1b[0m")
		}
		out.WriteByte('\n')
	}
	return out.String() + "\n " + buildVersion() + "\n\n"
}
