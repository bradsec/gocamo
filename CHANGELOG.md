# Changelog

## v1.1.1 - 2026-08-29

- Move pinned development tools into a separate `tools` module so the application module contains only runtime dependencies.

## v1.1.0 - 2026-08-29

- Require Go 1.27.0 and upgrade `golang.org/x/image` to v0.45.0.
- Prevent timed-out generation work from continuing after its worker returns.
- Correct image scaling for source images with non-zero bounds.
- Adopt `math/rand/v2` across pattern generation and ratio selection.
- Pin GitHub Actions to current immutable revisions.
- Return a non-zero exit status when any generation job fails.
- Add dimension, pixel, image-file, JSON-file, palette, color-count, and worker-memory limits.
- Reject trailing JSON documents and unsafe output-file replacement, including symlink targets.
- Report file-close failures from image loading and output writes.
- Pin golangci-lint and govulncheck in `go.mod` and enforce both in CI and releases.
- Publish SHA-256 checksums and build-provenance attestations with releases.
- Remove the Go Report Card badge from the README.
- Add preflight output-conflict handling with `-existing error|ask|overwrite|skip` and interactive `y`, `ya`, `n`, and `na` choices.
