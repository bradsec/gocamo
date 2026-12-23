package utils

import (
	"errors"
	"fmt"
	"runtime/debug"
	"strings"
)

// PrintBanner displays the gocamo ASCII art banner to the console.
// This function prints a stylized text banner using block characters to provide
// visual branding for the application startup, followed by the version.
func PrintBanner() {
	banner := `
▒▀▀▀ ▒▀▀█ ▒▀▀▀ ▒▀▀▓ █▀▓▀█ ▒▀▀█
▓ ▀█ ▓  ▒ ▓    ▓▀▀▓ ▓ █ ▒ ▓  ▒
▀▀▀▀ ▀▀▀▀ ▀▀▀▀ ▀  ▀ ▀ ▀ ▀ ▀▀▀▀`
	fmt.Println(banner)
	fmt.Println(buildVersion())
}

// buildVersion returns the version Go recorded in the binary, which comes from
// the git tag or the module version, or "dev" when there is none.
func buildVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return "dev"
	}
	return info.Main.Version
}

// TrackProgress monitors and displays a real-time progress bar for job completion.
// It receives job results through a channel and updates a visual progress bar showing
// completion percentage and counts. The function tracks both successful completions
// and errors, displaying error statistics when all jobs are finished.
//
// The progress bar uses Unicode block characters to create a visual representation
// of completion status and is updated in real-time as results are received.
//
// Parameters:
//   - results: A receive-only channel that delivers job completion results (nil for success, error for failure)
//   - total: The total number of jobs expected to complete
//   - done: A send-only channel used to signal when all jobs have completed
//
// The function will send true to the done channel and return when all jobs have been processed.
// If any jobs failed, it prints an error summary showing the number of failed jobs.
func TrackProgress(results <-chan error, total int, done chan<- bool) {
	_ = trackProgress(results, total)
	done <- true
}

// TrackProgressErrors reports progress and returns all job failures after the
// results channel is drained.
func TrackProgressErrors(results <-chan error, total int, done chan<- error) {
	done <- trackProgress(results, total)
}

func trackProgress(results <-chan error, total int) error {
	completed := 0
	var jobErrors []error
	for result := range results {
		if result != nil {
			jobErrors = append(jobErrors, result)
		}
		completed++
		printProgressBar(completed, total, 50)
		if completed == total {
			break
		}
	}
	fmt.Println() // Print a newline after the progress bar
	if len(jobErrors) > 0 {
		fmt.Printf("%d out of %d jobs failed.\n", len(jobErrors), total)
	}
	return errors.Join(jobErrors...)
}

func printProgressBar(done, total, width int) {
	if total <= 0 {
		return
	}

	percent := float64(done) / float64(total)
	filled := int(percent * float64(width))
	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
	fmt.Printf("\r[%s] %.1f%% (%d/%d)", bar, percent*100, done, total)
}
