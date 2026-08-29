# Changelog

## Unreleased

- Require Go 1.27.0 and upgrade `golang.org/x/image` to v0.45.0.
- Prevent timed-out generation work from continuing after its worker returns.
- Correct image scaling for source images with non-zero bounds.
- Adopt `math/rand/v2` across pattern generation and ratio selection.
- Pin GitHub Actions to current immutable revisions.
