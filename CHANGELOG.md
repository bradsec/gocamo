# Changelog

## Unreleased

- Keep the mobile preview visible while editing and remove the arrow that hid it.

## v1.8.0 - 2026-12-30

- Generate 4K desktop wallpapers and choose phone, tablet and iPad sizes. Zoom with the wheel, pinch or buttons, drag to pan, or view the pattern fullscreen.
- Keep the preview and actions visible while editing on a phone. Collapse the preview for more space or share the full PNG through the system share sheet.
- Start a fullscreen screensaver that prepares the next pattern in the background. Choose the interval, pause with Space or advance with Right Arrow.
- Speed up Leaf generation in the browser and CLI. Reuse the same PNG for sharing and downloading, and prevent saving an old pattern during a redraw.
- Include the changes from the unpublished v1.7 tags. CLI archives now include the README and licence, with checksums in `SHA256SUMS` and new ARM downloads for Linux and Windows. The Go package `pkg/config` is now internal.

## v1.7.1 - 2026-12-29

Both `v1.7.0` and `v1.7.1` were tagged but neither was published.

- Move the Go package `pkg/config` to `internal/config`. GoCamo is a program rather than a library, so other Go projects can no longer import it.
- Release downloads are now archives that include the README and licence, with names such as `gocamo_v1.6.0_linux_amd64.tar.gz`. The checksum file is now `SHA256SUMS`.
- Add downloads for 32-bit ARM Linux and ARM Windows.

## v1.6.0 - 2026-12-29

- Add a [web app](https://bradsec.github.io/gocamo/) that runs all 13 patterns in the browser using WebAssembly. Choose 2 to 12 colours, adjust their amounts and the block size, and download a PNG up to 2560 pixels per side.
- Shade the CLI banner in camouflage colours to suit the terminal. Use plain output when `NO_COLOR` is set or output is not a terminal.
- Correct the spelling of the `arctic_sentinel` and `arctic_storm` palettes in `colors.json`, which also changes their output file names.

## v1.5.1 - 2026-12-23

- Fix release binaries showing `+dirty` after the version in the banner.

## v1.5.0 - 2026-12-23

- Add 6 pattern types modelled on real military designs: `tigerstripe`, `dpm`, `m90`, `frogskin`, `chocolatechip`, and `vertikalka`. They work with `-b`, `-r`, `-effect`, `-style`, and `-guided`.
- Redraw `woodland` with large, smooth, rounded shapes, closer to M81 and easier to tell apart from `multicam`.
- Bring the shapes of all pattern types to a similar size at the same `-b`. Multicam, blob, marpat, fleck, and leaf are now drawn larger. Marpat pixels are twice as wide as before, so use half the `-b` for the old size.
- Fix `leaf` and `fleck` missing their `-r` colour ratios, by up to 16% when one colour dominates. `leaf` could also drop a colour entirely.
- Show the version under the startup banner.
- `-t all` and `-style all` now make 13 images instead of 7.

## v1.4.1 - 2026-12-22

- Change the `dirt` effect to patches of dust and ground-in grime. The mud splatter is gone, and dirt no longer gathers at the bottom, so the pattern can be applied at any angle.

## v1.4.0 - 2026-12-22

- Add `-effect` with four material effects, `fabric`, `worn`, `scratch`, and `dirt`, which can be combined and work with every pattern type and with photos.
- Add `-effect-level light|medium|heavy` to set their strength.
- Include active effects in output file names, so a version with `-noise`, `-edge`, or `-effect` no longer collides with the plain one. Names now list at most 12 colours to leave room.

## v1.3.0 - 2026-12-22

- Add `-style` to draw image-based camouflage in any pattern type's style, using the photo's colours and their balance.
- Add `-guided` to let the photo steer where each colour goes in a styled pattern.
- Rewrite the `-help` text with input choices and examples.
- Draw multicam in flat palette colours. The gradients between mid tones are gone, and `-r` ratios are now exact for every multicam colour.
- Extract photo colours by averaging instead of taking the brightest values, compare them by perceived difference, and always return the same colours for the same photo and settings.
- Limit image-based output without a style to exactly the extracted colours, with no blended ones.
- List at most 20 colours in output file names, so large palettes no longer exceed file name limits.
- Apply the `-existing` policies, including the `ask` prompt, to image-based output before generation starts.

## v1.2.0 - 2026-12-22

- Rewrite the woodland, multicam, blocks, blob, marpat, and fleck algorithms so each has a distinct style. The organic types now draw smooth contours instead of square pixels.
- Add the `leaf` pattern type, which `-t all` now includes.
- Honour `-r` colour ratios in every pattern type. Without `-r`, woodland, multicam, fleck, and leaf use their own colour balance; use `-r equal` for the previous default.
- Vary the underlying noise between images. It was previously the same in every run.
- Fix crashes in woodland and multicam on very narrow images.
- Fix extreme memory use when an input image has an extreme aspect ratio.
- Keep the existing file intact until its replacement is fully written when using `-existing overwrite`, and remove partial files after a failed write.
- Choose distinct starting colours for image clustering, reseed empty clusters, and stop once the result settles.
- Reject whitespace inside a `-c` colour value, such as `ff 0000`, instead of silently joining it.
- Require Go 1.27.5, remove the `golang.org/x/image` dependency, and update golangci-lint to v2.16.0, govulncheck to v1.11.0, and the pinned GitHub Actions.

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
