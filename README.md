<h1><img src="web/wordmark.svg" alt="GoCamo" width="440"></h1>

[![CI](https://github.com/bradsec/gocamo/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/bradsec/gocamo/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/bradsec/gocamo)](https://github.com/bradsec/gocamo/releases/latest)
[![Go version](https://img.shields.io/github/go-mod/go-version/bradsec/gocamo)](go.mod)
[![Go Reference](https://pkg.go.dev/badge/github.com/bradsec/gocamo.svg)](https://pkg.go.dev/github.com/bradsec/gocamo)
[![License](https://img.shields.io/github/license/bradsec/gocamo)](LICENSE)

**[Open the GoCamo web app](https://bradsec.github.io/gocamo/)**

## A digital camouflage pattern image generator written in Go

GOCAMO is a Go program that generates military-styled digital camouflage patterns. The patterns can be generated using custom color palettes specified in a JSON file or via command-line arguments. Images are saved in PNG format in the specified `output` directory. The output filename shows the HEX colors used (up to 12) and the resolution of the image. Two or more colors can be used in the palette of every pattern type.

## Web app

**[bradsec.github.io/gocamo](https://bradsec.github.io/gocamo/)**

[![The web app showing a woodland pattern beside its controls](samples/web-app.png)](https://bradsec.github.io/gocamo/)

There is nothing to install. The generator runs in your browser using WebAssembly. Nothing is uploaded. The page starts with a random palette and pattern. Select **Random camo** to change both or **Redraw** to generate a new image with the same settings.

Choose from 13 patterns, set a block size of 2 to 32 pixels, and add 2 to 12 colors. Adjust the amount of each color. Download the result as a PNG up to 2560 pixels per side.

Use the CLI for photos, material effects, noise, edge effects, or larger images.

## Features

- Generate digital camouflage patterns with customizable colors, unique patterns, and any resolution
- Configurable base pixel size for different pattern granularity
- Output images include color codes in the filename for easy reference
- Add fabric, wear, scratch, and dirt effects
- Turn a photo of the surroundings into camouflage in any of the pattern styles
- Multi-core processing for improved performance when generating multiple patterns

## Generation Speed

Generation speed depends on the number of images, resolution, and base pixel size. Higher resolution and smaller base pixel sizes require more processing time. The program uses Go's concurrency features to leverage multiple CPU cores when processing multiple color palettes from a JSON file, significantly improving performance on multi-core systems.

## Optimized File Size

The program will produce optimized small PNG file sizes for high-resolution patterns (when generating without `-noise` or `-edge`):
- About 480kB for a 4K woodland image (`-w 3840 -h 2160`). Other types range from 200kB (blocks) to 2MB (leaf)
- 1.6MB for a 4K woodland image with `-noise` added
- 7.3MB for a 4K woodland image with `-edge` details added
- 8.6MB for a 4K woodland image with `-noise` and `-edge` details added

## Pattern Types

Each type has its own algorithm and look. blocks and marpat are built from square pixels; the other types are not tied to a pixel grid. Eleven types follow real military designs, while blocks and blob are original. The patterns are inspired by military designs and are not certified reproductions of any issued pattern.

### woodland (set using `-t woodland`, default if no type specified)

In the style of US M81 woodland: large, rounded, interlocking blobs with smooth outlines and winding branch-like strokes on top. Colours are layered by brightness, from the lightest at the back to the darkest in the branches, whatever their order in the palette.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t woodland -w 900 -h 900
```

![Sample Images](samples/gocamo_000_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_woodland_w900x900.png)

### multicam (set using `-t multicam`)

In the style of MultiCam and OCP: broad areas of the mid tones broken up by small, horizontally stretched islands, dark twigs, and pale flecks. Every shape is a flat palette colour with a crisp edge.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t multicam -w 900 -h 900
```

![Sample Images](samples/gocamo_001_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_multicam_w900x900.png)

### blocks (set using `-t blocks`)

Bold geometric camouflage made of rectangular slabs in several sizes. Every edge is a straight horizontal or vertical run, with larger blocks than marpat.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t blocks -w 900 -h 900
```

![Sample Images](samples/gocamo_002_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_blocks_w900x900.png)

### blob (set using `-t blob`)

Smooth, rounded, evenly sized blobs with no ragged edges and no directional flow.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t blob -w 900 -h 900
```

![Sample Images](samples/gocamo_003_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_blob_w900x900.png)

### marpat (set using `-t marpat`)

In the style of MARPAT and CADPAT: large disruptive shapes whose edges dissolve into single pixels and small rectangles. marpat uses 45/30/15/10 colour ratios in palette order by default when no custom `-r` value is provided.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t marpat -w 900 -h 900
```

![Sample Images](samples/gocamo_004_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_marpat_w900x900.png)

### fleck (set using `-t fleck`)

In the style of German Flecktarn: rounded spots that merge into solid patches at the centre of each cluster and scatter into separate dots around its edge. Colours are layered by brightness, with the darkest spots on top.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t fleck -w 900 -h 900
```

![Sample Images](samples/gocamo_005_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_fleck_w900x900.png)

### leaf (set using `-t leaf`)

Layered foliage in the tradition of the ERDL leaf pattern: overlapping smooth and oak-like leaves with veins, dark twigs, and shadow in the gaps for depth. Neighbouring leaves share a colour, so they also form larger disruptive patches. The darkest palette colour is used for shadow and twigs.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t leaf -w 900 -h 900
```

![Sample Images](samples/gocamo_006_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_leaf_w900x900.png)

### tigerstripe (set using `-t tigerstripe`)

In the style of Vietnam-era tiger stripe: long, torn horizontal stripes dominated by the darkest colour, with the mid tones nested between them and thin traces of the lightest.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t tigerstripe -w 900 -h 900
```

![Sample Images](samples/gocamo_007_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_tigerstripe_w900x900.png)

### dpm (set using `-t dpm`)

In the style of British DPM: curling hooks and swooshes, partly edged with loose hatching and dots, under thin curved dark strokes.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t dpm -w 900 -h 900
```

![Sample Images](samples/gocamo_008_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_dpm_w900x900.png)

### m90 (set using `-t m90`)

In the style of Swedish M90: large, flat polygons with long straight edges and sharp points, and no small detail.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t m90 -w 900 -h 900
```

![Sample Images](samples/gocamo_009_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_m90_w900x900.png)

### frogskin (set using `-t frogskin`)

In the style of US M1942 frogskin: lumpy rounded spots in loose clusters, some with an off-centre patch of a second colour.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t frogskin -w 900 -h 900
```

![Sample Images](samples/gocamo_010_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_frogskin_w900x900.png)

### chocolatechip (set using `-t chocolatechip`)

In the style of the US six-colour desert pattern: smooth horizontal bands scattered with small dark pebbles, each with a light highlight.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t chocolatechip -w 900 -h 900
```

![Sample Images](samples/gocamo_011_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_chocolatechip_w900x900.png)

### vertikalka (set using `-t vertikalka`)

In the style of Russian VSR-93, nicknamed "vertikalka" (vertical): tall, wavering vertical columns with ragged tongues.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t vertikalka -w 900 -h 900
```

![Sample Images](samples/gocamo_012_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_vertikalka_w900x900.png)

### all (set using `-t all`)
The all option generates patterns using all 13 pattern types for each color palette provided. This is useful when you want to see all pattern variations for comparison or when generating a complete set of patterns from the same color scheme.

```terminal
gocamo -c "#46482f,#6d6851,#9b967f,#1e2415" -t all -w 900 -h 900
```

When using `-t all`, the tool generates one pattern per algorithm (13 in total) for each color palette.

## Base Pixel Size (`-b`)

The `-b` flag controls the scale of the pattern. For blocks and marpat, the squares are sized in multiples of it; for the other types it scales the shapes. Lower values produce finer, more detailed patterns; higher values produce larger, bolder shapes. All pattern types have a similar shape size at the same `-b`, so they can be compared or mixed at the default. They also scale together — use `-b` to match the pattern granularity to your output resolution or intended use.

`-b 4` (default — fine detail)

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t woodland -b 4 -w 600 -h 400
```

![Sample b=4](samples/woodland_b4_w600x400.png)

`-b 8` (medium grain)

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t woodland -b 8 -w 600 -h 400
```

![Sample b=8](samples/woodland_b8_w600x400.png)

`-b 16` (coarse / large shapes)

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t woodland -b 16 -w 600 -h 400
```

![Sample b=16](samples/woodland_b16_w600x400.png)

## Material Effects (`-effect`)

These make the pattern look like a used material. They are off by default and work with every pattern type and with photos.

| Effect | Look | Sample |
| --- | --- | --- |
| `fabric` | Woven ripstop cloth with uneven threads | ![fabric](samples/effect_fabric.png) |
| `worn` | Sun-faded areas, with the most faded spots rubbed through to a pale base | ![worn](samples/effect_worn.png) |
| `scratch` | Fine scratches, a few deep ones, and patches of scuffs | ![scratch](samples/effect_scratch.png) |
| `dirt` | Patches of dust and ground-in grime, spread at random with no up or down | ![dirt](samples/effect_dirt.png) |

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t woodland -w 640 -h 640 -effect worn
```

Combine effects with commas. They are always applied in the order of the table, whatever order you list them in:

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t woodland -w 640 -h 640 -effect fabric,worn,scratch,dirt
```

![all effects combined](samples/effect_combined.png)

Set the strength of all chosen effects with `-effect-level light`, `medium` (default), or `heavy`:

| `light` | `medium` | `heavy` |
| --- | --- | --- |
| ![light](samples/effect_level_light.png) | ![medium](samples/effect_level_medium.png) | ![heavy](samples/effect_level_heavy.png) |

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t woodland -w 640 -h 640 -effect worn,scratch -effect-level heavy
```

Effects add shades outside the palette and make files larger. The file name lists the effects used, including `-noise` and `-edge`.

## Pixel Effects (`-edge`, `-noise`)

Both flags add per-pixel texture on top of any pattern type. They are off by default and can be combined with each other and with `-effect`.

- `-noise` gives every pixel a 5% chance of being blended 50/50 with a randomly chosen palette colour. The result is a sparse speckle scattered across the whole image, with dots taking on tints of the other palette colours.
- `-edge` adds detail along the base pixel grid: pixels on block boundaries (every `-b` pixels) get a 40% chance of a small random brightness variation. The result is a subtle grid-aligned texture that breaks up the hard edges between blocks.

Both effects increase PNG file size considerably because they reduce the large flat-colour areas that compress well (see Optimized File Size above).

`-noise`

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t blocks -w 600 -h 400 -noise
```

![Sample noise](samples/blocks_noise_w600x400.png)

`-edge`

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t blocks -w 600 -h 400 -edge
```

![Sample edge](samples/blocks_edge_w600x400.png)

`-noise -edge`

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t blocks -w 600 -h 400 -noise -edge
```

![Sample noise and edge](samples/blocks_noise_edge_w600x400.png)

---

### image (set using `-t image`, uses images in the `input` directory as reference)
Builds camouflage from a photo of the surroundings. The main colours are extracted from the photo and always come out the same for the same photo and settings. Set how many with `-k` (default 4).

There are three ways to use the photo:

| Options | Result |
| --- | --- |
| `-t image` | A simplified, blocky version of the photo itself |
| `-t image -style leaf` | The photo's colours drawn in a pattern type's style. Each colour covers as much of the pattern as it does of the photo |
| `-t image -style leaf -guided` | As above, and the photo also steers where each colour goes, without the scene being drawn |

Reference (source) photo:

![Sample Images](input/photo_jungle.jpg)

```terminal
gocamo -t image -w 900 -h 900
```

Pattern result with default `-b 4` and 4 colors `k 4`:

![Sample Images](samples/image_k4.png)

```terminal
gocamo -t image -w 900 -h 900 -b 10
```

Pattern result with `-b 10` and 4 colors:

![Sample Images](samples/image_b10_k4.png)

```terminal
gocamo -t image -w 900 -h 900 -k 16
```

Pattern result with default `-b 4` and 16 colors `-k 16`:

![Sample Images](samples/image_k16.png)

```terminal
gocamo -t image -w 900 -h 900 -b 10 -k 16
```

Pattern result with `-b 10` and 16 colors `-k 16`:

![Sample Images](samples/image_b10_k16.png)

#### Photo colours in a pattern style (`-style`, `-guided`)

`-style` accepts any pattern type, or `all` for one image per type. Without `-guided` the pattern has no fixed layout, which suits camouflage used anywhere in that environment. With `-guided`, light and dark areas loosely follow the photo.

```terminal
gocamo -t image -style leaf -w 600 -h 600
gocamo -t image -style leaf -guided -w 600 -h 600
gocamo -t image -style all -guided -w 600 -h 600
```

All samples use the reference photo above with the default 4 colours:

| Style | `-style` | `-style` with `-guided` |
| --- | --- | --- |
| woodland | ![woodland style](samples/image_style_woodland.png) | ![woodland style guided](samples/image_guided_woodland.png) |
| multicam | ![multicam style](samples/image_style_multicam.png) | ![multicam style guided](samples/image_guided_multicam.png) |
| blocks | ![blocks style](samples/image_style_blocks.png) | ![blocks style guided](samples/image_guided_blocks.png) |
| blob | ![blob style](samples/image_style_blob.png) | ![blob style guided](samples/image_guided_blob.png) |
| marpat | ![marpat style](samples/image_style_marpat.png) | ![marpat style guided](samples/image_guided_marpat.png) |
| fleck | ![fleck style](samples/image_style_fleck.png) | ![fleck style guided](samples/image_guided_fleck.png) |
| leaf | ![leaf style](samples/image_style_leaf.png) | ![leaf style guided](samples/image_guided_leaf.png) |
| tigerstripe | ![tigerstripe style](samples/image_style_tigerstripe.png) | ![tigerstripe style guided](samples/image_guided_tigerstripe.png) |
| dpm | ![dpm style](samples/image_style_dpm.png) | ![dpm style guided](samples/image_guided_dpm.png) |
| m90 | ![m90 style](samples/image_style_m90.png) | ![m90 style guided](samples/image_guided_m90.png) |
| frogskin | ![frogskin style](samples/image_style_frogskin.png) | ![frogskin style guided](samples/image_guided_frogskin.png) |
| chocolatechip | ![chocolatechip style](samples/image_style_chocolatechip.png) | ![chocolatechip style guided](samples/image_guided_chocolatechip.png) |
| vertikalka | ![vertikalka style](samples/image_style_vertikalka.png) | ![vertikalka style guided](samples/image_guided_vertikalka.png) |

Use `-r` to replace the photo's own colour balance. The ratios then apply from the photo's most common colour to its least common.




## Installing

Building from source requires Go 1.27.5 or later.

### Option 1 Download the pre-built Binary files from [Releases](https://github.com/bradsec/gocamo/releases)

Unpack the archive for your system. `SHA256SUMS` lists the checksums, and `gh attestation verify FILE --repo bradsec/gocamo` confirms that GitHub built the file from this repository.

### Option 2 Use Go to install the latest version
If you have Go installed (https://go.dev/doc/install) you can install the latest version of gocamo with this command:
```terminal
go install github.com/bradsec/gocamo/cmd/gocamo@latest
```

### Option 3 Clone Repo and Build

```terminal
git clone https://github.com/bradsec/gocamo.git
cd gocamo
go build -o gocamo ./cmd/gocamo
# Copy the gocamo binary/executable to a directory in your system PATH
```

## Examples commands

1. Generate a single pattern with specified colors (defaults to woodland pattern):
   ```
   # Three color woodland pattern (default)
   gocamo -c "#ffffff,#012169,#e4002b"

   # Three color blob pattern
   gocamo -c "#ffffff,#012169,#e4002b" -t blob

   # Three color blocks pattern
   gocamo -c "#ffffff,#012169,#e4002b" -t blocks

   # Generate all 13 pattern types with same colors
   gocamo -c "#ffffff,#012169,#e4002b" -t all
   ```

2. Process multiple color palettes from a JSON file:
   ```
   # All color schemes as blob patterns
   gocamo -j colors.json -t blob

   # Process all color schemes in `colors.json` (defaults to woodland)
   gocamo -j colors.json

   # Generate all 13 pattern types for each color scheme in JSON file
   gocamo -j colors.json -t all
   ```

3. Make pattern from images use `-t image`, this option looks in the image input directory default `input` and processes the images, identifying clusters of colors to produce patterns based on the images. Will batch process any images in the directory. Change input directory with `-i` flag. Use `-b` to increase block pixel size in output pattern.
   ```
   gocamo -t image -b 10

   # Use the photo's colours in the leaf style
   gocamo -t image -style leaf
   ```

4. Set custom dimensions:
   ```
   gocamo -j colors.json -w 3840 -h 2160
   ```

5. Set base pixel size (increase or decrease pixels in patterns):
   ```
   gocamo -c "#ffffff,#012169,#e4002b" -b 6
   ```

6. Specify output directory:
   ```
   gocamo -j colors.json -o output_folder
   ```

7. Use specific number of CPU cores:
   ```
   gocamo -j colors.json -cores 4
   ```
8. Add noise to image (larger file size)
   ```
   gocamo -c "#ffffff,#012169,#e4002b" -noise
   ```
9. Add edge details to image (larger file size)
   ```
   gocamo -c "#ffffff,#012169,#e4002b" -edge
   ```
10. Add noise and edge details (largest file size)
   ```
   gocamo -c "#ffffff,#012169,#e4002b" -noise -edge
   ```

11. Apply milspec colour ratios (45/30/15/10%) to all pattern types:
    ```
    gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t all -r milspec -w 900 -h 900
    ```
    The `milspec` preset sets asymmetric colour coverage modelled on real military patterns — the first colour dominates at 45%, giving the base tone visual weight. Ratios always follow palette order. Without `-r`, blocks and blob use equal shares, marpat uses its 45/30/15/10 split, and the other types use their own balance, in some cases only for palettes of three or more colours. Use `-r equal` to force equal shares.

## Paths

- New patterns will save to output directory (default is output)
- Existing output files use the `-existing` policy. The default, `error`, stops during preflight before pattern generation begins.

Existing-file policies:

- `-existing error`: stop at the first conflict before generating patterns. This is the default and is safe for scripts.
- `-existing ask`: prompt with `y` for this file, `ya` for this and all remaining files, `n` to skip this file, or `na` to skip this and all remaining files.
- `-existing overwrite`: replace every conflicting output file without prompting.
- `-existing skip`: skip every conflicting output file without prompting.

Use `ask` only in an interactive terminal. For automation, select `error`, `overwrite`, or `skip` explicitly.

## Resource Limits

- Output width and height must each be no greater than 8192 pixels.
- A generated image may contain at most 33,554,432 pixels.
- Image input files may be at most 64 MiB and must satisfy the same dimension and pixel limits.
- Image color clustering accepts `-k` values from 1 through 256.
- JSON palette files may be at most 4 MiB, with at most 10,000 palettes and 256 colors per palette.
- Worker concurrency is reduced automatically for large images to bound aggregate memory use.

## Command Line Usage

The CLI shades the startup banner in camouflage colors supported by your terminal. It prints the banner without color when you set `NO_COLOR` or direct output anywhere other than a terminal.

Output of `gocamo -help`:

```
Usage: gocamo [options]

Colors come from one of:
  -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a"   a list of hex colors
  -j colors.json                         a file of color palettes
  -t image                               the photos in the -i directory

Examples:
  gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t leaf -w 900 -h 900
  gocamo -j colors.json -t all
  gocamo -t image -style woodland -guided
  gocamo -j colors.json -effect worn,scratch

Options (-h sets the height, use -help for this text):
  -b int
    	Pattern scale in pixels: higher values draw larger shapes.
    	Adjusted to divide evenly into the width and height (default 4)
  -c colors
    	Use a comma-separated list of 2 or more hex colors
  -cores int
    	Number of CPU cores to use, up to all available
  -edge
    	Add edge details to the pattern (larger files)
  -effect effects
    	Material effects, one or more separated by commas: fabric, worn, scratch, dirt (larger files)
  -effect-level level
    	Strength level of every -effect: light, medium, or heavy (default "medium")
  -existing string
    	What to do when an output file exists: error, ask, overwrite, or skip (default "error")
  -guided
    	Let the photo steer where each color goes (-style only)
  -h int
    	Image height in pixels (default 1500)
  -i directory
    	Input directory of JPEG and PNG photos. Setting it implies -t image (default "input")
  -j file
    	Use every color palette in a JSON file
  -k int
    	Number of main colors to take from each photo, 1 to 256 (-t image only) (default 4)
  -noise
    	Add noise to the pattern (larger files)
  -o directory
    	Output directory for generated images (default "output")
  -r ratios
    	Color ratios in palette order: equal, random, milspec (45/30/15/10%), or integers like 2,1,3.
    	Default: the pattern's own balance, or the photo's balance with -style
  -style style
    	Draw each photo's colors in the style of a pattern type:
    	woodland, multicam, blocks, blob, marpat, fleck, leaf, tigerstripe,
    	dpm, m90, frogskin, chocolatechip, vertikalka, or all (-t image only)
  -t type
    	Pattern type: woodland, multicam, blocks, blob, marpat, fleck, leaf, tigerstripe,
    	dpm, m90, frogskin, chocolatechip, vertikalka, all, or image (default "woodland")
  -w int
    	Image width in pixels (default 1500)
```

## JSON Input Format

When using the `-j` flag to process multiple patterns, you need to provide a JSON file containing color palettes. An example `colors.json` file is included in the repository. The format is as follows:

```json
[
  {
    "name": "woodland_sentinel",
    "colors": [
      "#5e8553",
      "#5c4f42",
      "#333330",
      "#c1bc94"
    ]
  },
  {
    "name": "mountain_mist",
    "colors": [
      "#9bb0c1",
      "#c4cecc",
      "#62779d",
      "#414458"
    ]
  }
]
```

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

## License

MIT. See [LICENSE](LICENSE).
