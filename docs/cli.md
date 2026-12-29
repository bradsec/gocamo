# Command-line reference

## Examples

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

3. Use `-t image` to process every image in `input`. GoCamo groups similar colors in each image to create a pattern. Change the directory with `-i` or increase the block size with `-b`.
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
    The `milspec` preset sets asymmetric colour coverage modelled on real military patterns. The first colour dominates at 45%, giving the base tone visual weight. Ratios always follow palette order. Without `-r`, blocks and blob use equal shares, marpat uses its 45/30/15/10 split, and the other types use their own balance, in some cases only for palettes of three or more colours. Use `-r equal` to force equal shares.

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

When using the `-j` flag to process multiple patterns, you need to provide a JSON file containing color palettes. An example [`colors.json`](../colors.json) file is included in the repository. The format is as follows:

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
