# Patterns and sizing

## Pattern Types

Each type has its own algorithm and look. blocks and marpat are built from square pixels; the other types are not tied to a pixel grid. Eleven types follow real military designs, while blocks and blob are original. The patterns are inspired by military designs and are not certified reproductions of any issued pattern.

### woodland (set using `-t woodland`, default if no type specified)

In the style of US M81 woodland: large, rounded, interlocking blobs with smooth outlines and winding branch-like strokes on top. Colours are layered by brightness, from the lightest at the back to the darkest in the branches, whatever their order in the palette.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t woodland -w 900 -h 900
```

![Sample Images](../samples/gocamo_000_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_woodland_w900x900.png)

### multicam (set using `-t multicam`)

In the style of MultiCam and OCP: broad areas of the mid tones broken up by small, horizontally stretched islands, dark twigs, and pale flecks. Every shape is a flat palette colour with a crisp edge.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t multicam -w 900 -h 900
```

![Sample Images](../samples/gocamo_001_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_multicam_w900x900.png)

### blocks (set using `-t blocks`)

Bold geometric camouflage made of rectangular slabs in several sizes. Every edge is a straight horizontal or vertical run, with larger blocks than marpat.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t blocks -w 900 -h 900
```

![Sample Images](../samples/gocamo_002_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_blocks_w900x900.png)

### blob (set using `-t blob`)

Smooth, rounded, evenly sized blobs with no ragged edges and no directional flow.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t blob -w 900 -h 900
```

![Sample Images](../samples/gocamo_003_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_blob_w900x900.png)

### marpat (set using `-t marpat`)

In the style of MARPAT and CADPAT: large disruptive shapes whose edges dissolve into single pixels and small rectangles. marpat uses 45/30/15/10 colour ratios in palette order by default when no custom `-r` value is provided.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t marpat -w 900 -h 900
```

![Sample Images](../samples/gocamo_004_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_marpat_w900x900.png)

### fleck (set using `-t fleck`)

In the style of German Flecktarn: rounded spots that merge into solid patches at the centre of each cluster and scatter into separate dots around its edge. Colours are layered by brightness, with the darkest spots on top.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t fleck -w 900 -h 900
```

![Sample Images](../samples/gocamo_005_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_fleck_w900x900.png)

### leaf (set using `-t leaf`)

Layered foliage in the tradition of the ERDL leaf pattern: overlapping smooth and oak-like leaves with veins, dark twigs, and shadow in the gaps for depth. Neighbouring leaves share a colour, so they also form larger disruptive patches. The darkest palette colour is used for shadow and twigs.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t leaf -w 900 -h 900
```

![Sample Images](../samples/gocamo_006_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_leaf_w900x900.png)

### tigerstripe (set using `-t tigerstripe`)

In the style of Vietnam-era tiger stripe: long, torn horizontal stripes dominated by the darkest colour, with the mid tones nested between them and thin traces of the lightest.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t tigerstripe -w 900 -h 900
```

![Sample Images](../samples/gocamo_007_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_tigerstripe_w900x900.png)

### dpm (set using `-t dpm`)

In the style of British DPM: curling hooks and swooshes, partly edged with loose hatching and dots, under thin curved dark strokes.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t dpm -w 900 -h 900
```

![Sample Images](../samples/gocamo_008_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_dpm_w900x900.png)

### m90 (set using `-t m90`)

In the style of Swedish M90: large, flat polygons with long straight edges and sharp points, and no small detail.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t m90 -w 900 -h 900
```

![Sample Images](../samples/gocamo_009_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_m90_w900x900.png)

### frogskin (set using `-t frogskin`)

In the style of US M1942 frogskin: lumpy rounded spots in loose clusters, some with an off-centre patch of a second colour.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t frogskin -w 900 -h 900
```

![Sample Images](../samples/gocamo_010_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_frogskin_w900x900.png)

### chocolatechip (set using `-t chocolatechip`)

In the style of the US six-colour desert pattern: smooth horizontal bands scattered with small dark pebbles, each with a light highlight.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t chocolatechip -w 900 -h 900
```

![Sample Images](../samples/gocamo_011_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_chocolatechip_w900x900.png)

### vertikalka (set using `-t vertikalka`)

In the style of Russian VSR-93, nicknamed "vertikalka" (vertical): tall, wavering vertical columns with ragged tongues.

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t vertikalka -w 900 -h 900
```

![Sample Images](../samples/gocamo_012_custom_5a6b3c_d4c5a7_4a3f2a_2d362a_vertikalka_w900x900.png)

### all (set using `-t all`)
The all option generates patterns using all 13 pattern types for each color palette provided. This is useful when you want to see all pattern variations for comparison or when generating a complete set of patterns from the same color scheme.

```terminal
gocamo -c "#46482f,#6d6851,#9b967f,#1e2415" -t all -w 900 -h 900
```

When using `-t all`, the tool generates one pattern per algorithm (13 in total) for each color palette.

## Base Pixel Size (`-b`)

The `-b` flag controls the scale of the pattern. For blocks and marpat, the squares are sized in multiples of it; for the other types it scales the shapes. Lower values produce finer, more detailed patterns; higher values produce larger, bolder shapes. All pattern types have a similar shape size at the same `-b`, so they can be compared or mixed at the default. They also scale together. Use `-b` to match the pattern granularity to your output resolution or intended use.

`-b 4` (default, fine detail)

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t woodland -b 4 -w 600 -h 400
```

![Sample b=4](../samples/woodland_b4_w600x400.png)

`-b 8` (medium grain)

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t woodland -b 8 -w 600 -h 400
```

![Sample b=8](../samples/woodland_b8_w600x400.png)

`-b 16` (coarse / large shapes)

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t woodland -b 16 -w 600 -h 400
```

![Sample b=16](../samples/woodland_b16_w600x400.png)

## Generation Speed

Generation speed depends on the number of images, resolution, and base pixel size. Higher resolution and smaller base pixel sizes require more processing time. The program uses Go's concurrency features to leverage multiple CPU cores when processing multiple color palettes from a JSON file, significantly improving performance on multi-core systems.

## Optimized File Size

High-resolution patterns compress well without `-noise` or `-edge`. Here are some typical PNG sizes.

- About 480kB for a 4K woodland image (`-w 3840 -h 2160`). Other types range from 200kB (blocks) to 2MB (leaf)
- 1.6MB for a 4K woodland image with `-noise` added
- 7.3MB for a 4K woodland image with `-edge` details added
- 8.6MB for a 4K woodland image with `-noise` and `-edge` details added
