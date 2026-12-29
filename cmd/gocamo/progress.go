package main

import (
	"errors"
	"fmt"
	"strings"
)

// trackProgress draws a progress bar until total results arrive or the channel
// closes, prints how many jobs failed, and returns their errors joined.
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
