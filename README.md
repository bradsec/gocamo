<h1><img src="web/wordmark.svg" alt="GoCamo" width="440"></h1>

[![CI](https://github.com/bradsec/gocamo/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/bradsec/gocamo/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/bradsec/gocamo)](https://github.com/bradsec/gocamo/releases/latest)
[![Go version](https://img.shields.io/github/go-mod/go-version/bradsec/gocamo)](go.mod)
[![Go Reference](https://pkg.go.dev/badge/github.com/bradsec/gocamo.svg)](https://pkg.go.dev/github.com/bradsec/gocamo)
[![License](https://img.shields.io/github/license/bradsec/gocamo)](LICENSE)

GoCamo generates military-style digital camouflage patterns as PNG images in your browser or from the command line using Go.

## Web app

**[bradsec.github.io/gocamo](https://bradsec.github.io/gocamo/)**

[![The web app showing a woodland pattern beside its controls](samples/web-app.png)](https://bradsec.github.io/gocamo/)

There is nothing to install. The generator runs in your browser using WebAssembly. Nothing is uploaded. The page starts with a random palette and pattern. Select **Random camo** to change both or **Redraw** to generate a new image with the same settings.

Choose from 13 patterns, set a block size of 2 to 32 pixels, and add 2 to 12 colors. Adjust the amount of each color. Choose Full HD, 2K QHD or 4K UHD (3840 × 2160) for desktop wallpapers. The **Size** menu also includes portrait presets for Galaxy, Pixel and iPhone, plus landscape presets for Galaxy Tab, Pixel Tablet and iPad. Choose the closest screen shape or swap width and height in **Custom** for the other orientation.

Custom PNGs support up to 3840 pixels per side and 8,294,400 pixels in total. Generation time depends on your device, pattern and resolution.

Use the mouse wheel or pinch for smooth zoom. The **−** and **+** buttons step through 25% marks. Drag to pan. Double-click or double-tap to switch between **1:1** (actual size) and **Fit**. Fit shows the whole pattern without enlarging it beyond 100%. The fullscreen button opens the current pattern and restores your previous view on exit.

On phones, the preview and action buttons stay visible while you scroll through the settings. Tap the arrow on the preview to collapse it and **Show preview** to bring it back.

On supported devices, tap **Share** or **Share / Save** to open the system share sheet. On iPhone, choose **Save Image** to add the PNG to Photos. Both sharing and downloading use the full image at the selected resolution.

On desktop browsers with fullscreen support, choose an interval and start **Screensaver**. The next pattern renders in the background. The current pattern stays visible until the interval ends (5 seconds by default) and the next image is ready. Move the mouse to see the pattern and palette. Press Space to pause or resume, Right Arrow to advance, and Escape or click to return to your unchanged preview.

Use the CLI for photos, material effects, noise, edge effects, or larger images.

## Features

- Choose from 13 patterns and adjust the scale with the base pixel size.
- Use two or more colors for any pattern and control how much of each color appears.
- Generate patterns from a photo or supply hex colors on the command line or in JSON.
- Set the output resolution and add fabric, wear, scratches, dirt, noise or edge details.
- Process multiple palettes across CPU cores.

| Pattern | Appearance |
| --- | --- |
| `woodland` (default) | Interlocking shapes and winding branches |
| `multicam` | Broad patches, horizontal islands and pale flecks |
| `blocks` | Large rectangles in several sizes |
| `blob` | Smooth, evenly sized blobs |
| `marpat` | Large shapes with pixelated edges |
| `fleck` | Clusters of spots that scatter at the edges |
| `leaf` | Overlapping leaves, veins and twigs |
| `tigerstripe` | Long, torn horizontal stripes |
| `dpm` | Curling hooks with hatching and dots |
| `m90` | Large, sharp polygons |
| `frogskin` | Rounded spots in loose clusters |
| `chocolatechip` | Horizontal bands with highlighted pebbles |
| `vertikalka` | Tall, wavering columns |

[Compare all 13 patterns and base pixel sizes](docs/patterns.md).

## Requirements

The web app and pre-built CLI need no Go installation.
Building from source requires [Go 1.27.5 or later](https://go.dev/doc/install).

## Installation

### Download the CLI

Choose the archive for your system from [Releases](https://github.com/bradsec/gocamo/releases).
Unpack it and put the executable on your `PATH`.

`SHA256SUMS` lists the checksums. Run `gh attestation verify FILE --repo bradsec/gocamo` to confirm that GitHub built the file from this repository.

### Install the latest version with Go

```terminal
go install github.com/bradsec/gocamo/cmd/gocamo@latest
```

### Build from source

```terminal
git clone https://github.com/bradsec/gocamo.git
cd gocamo
go build -o gocamo ./cmd/gocamo
# Copy the gocamo binary/executable to a directory in your system PATH
```

## Quick start

Run this command to generate a three-color woodland pattern.

```terminal
gocamo -c "#ffffff,#012169,#e4002b"
```

Look in `output` for a 1500 × 1500 PNG. The filename includes the resolution and up to 12 hex color codes.
If a file already exists, GoCamo stops before generating any patterns. See [output paths and conflict handling](docs/cli.md#paths).

## Usage

### Compare patterns

Generate all 13 patterns with the same palette at 900 × 900 pixels.

```terminal
gocamo -c "#46482f,#6d6851,#9b967f,#1e2415" -t all -w 900 -h 900
```

### Add texture

Give a woodland pattern a worn finish.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t woodland -w 640 -h 640 -effect worn
```

See [material and pixel effects](docs/effects.md) for samples and combinations.

### Use a photo

Place photos in `input`. Draw a leaf pattern with each photo's colors and proportions.

```terminal
gocamo -t image -style leaf
```

See [photo styles and guided placement](docs/photos.md) to compare the results.

### Generate a batch

Use the sample [colors.json](colors.json) to create a 4K woodland pattern for each palette.

```terminal
gocamo -j colors.json -w 3840 -h 2160
```

See the [JSON format](docs/cli.md#json-input-format), [more examples](docs/cli.md#examples) and [all CLI options](docs/cli.md#command-line-usage).

## Limitations

The military-inspired patterns are not certified reproductions of issued designs.
CLI images can have up to 8192 pixels per side and 33,554,432 pixels in total.
See [resource limits](docs/cli.md#resource-limits), [generation speed](docs/patterns.md#generation-speed) and [PNG file sizes](docs/patterns.md#optimized-file-size).

## Development

Run the same build, static analysis, and race-enabled test checks used by CI:

```terminal
go build ./...
go vet ./...
go -C tools tool golangci-lint run --config ../.golangci.yml ../...
go -C tools tool govulncheck ../...
go test -race ./...
```

The lint and vulnerability tools are pinned in the separate `tools/go.mod` module; no separate global installation is required. The application itself uses only the Go standard library.

### Build and test the web app

Build from the repository root, then serve `web/dist` with any static web server.

```terminal
sh web/build.sh
```

After building, run the browser tests from `web/test`.

```terminal
cd web/test
npm ci && npx playwright install && npm test
```

## Support

If you find this useful, please consider starring the repository. It helps others discover the project. You can also show your support for the development of this project through [Ko-fi](https://ko-fi.com/bradsec).

[Report a problem on GitHub](https://github.com/bradsec/gocamo/issues).

## Credits and acknowledgements

- The web app uses the [Archivo font](https://github.com/Omnibus-Type/Archivo) by The Archivo Project Authors (Omnibus-Type), licensed under the [SIL Open Font License 1.1](web/fonts/archivo-OFL.txt).
- [`wasm_exec.js`](https://github.com/golang/go) by The Go Authors runs the Go code in the browser. The web app build copies it from the Go toolchain. It uses the [BSD 3-Clause licence](https://go.dev/LICENSE).

## Licence

MIT. See [LICENSE](LICENSE).
