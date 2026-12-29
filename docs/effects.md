# Effects

## Material Effects (`-effect`)

These make the pattern look like a used material. They are off by default and work with every pattern type and with photos.

| Effect | Look | Sample |
| --- | --- | --- |
| `fabric` | Woven ripstop cloth with uneven threads | ![fabric](../samples/effect_fabric.png) |
| `worn` | Sun-faded areas, with the most faded spots rubbed through to a pale base | ![worn](../samples/effect_worn.png) |
| `scratch` | Fine scratches, a few deep ones, and patches of scuffs | ![scratch](../samples/effect_scratch.png) |
| `dirt` | Patches of dust and ground-in grime, spread at random with no up or down | ![dirt](../samples/effect_dirt.png) |

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t woodland -w 640 -h 640 -effect worn
```

Combine effects with commas. They are always applied in the order of the table, whatever order you list them in:

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t woodland -w 640 -h 640 -effect fabric,worn,scratch,dirt
```

![all effects combined](../samples/effect_combined.png)

Set the strength of all chosen effects with `-effect-level light`, `medium` (default), or `heavy`:

| `light` | `medium` | `heavy` |
| --- | --- | --- |
| ![light](../samples/effect_level_light.png) | ![medium](../samples/effect_level_medium.png) | ![heavy](../samples/effect_level_heavy.png) |

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t woodland -w 640 -h 640 -effect worn,scratch -effect-level heavy
```

Effects add shades outside the palette and make files larger. The file name lists the effects used, including `-noise` and `-edge`.

## Pixel Effects (`-edge`, `-noise`)

Both flags add per-pixel texture on top of any pattern type. They are off by default and can be combined with each other and with `-effect`.

- `-noise` gives every pixel a 5% chance of being blended 50/50 with a randomly chosen palette colour. The result is a sparse speckle scattered across the whole image, with dots taking on tints of the other palette colours.
- `-edge` adds detail along the base pixel grid: pixels on block boundaries (every `-b` pixels) get a 40% chance of a small random brightness variation. The result is a subtle grid-aligned texture that breaks up the hard edges between blocks.

Both effects increase PNG file size considerably because they reduce the large flat-colour areas that compress well (see [Optimized File Size](patterns.md#optimized-file-size)).

`-noise`

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t blocks -w 600 -h 400 -noise
```

![Sample noise](../samples/blocks_noise_w600x400.png)

`-edge`

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t blocks -w 600 -h 400 -edge
```

![Sample edge](../samples/blocks_edge_w600x400.png)

`-noise -edge`

```terminal
gocamo -c "#5a6b3c,#d4c5a7,#4a3f2a,#2d362a" -t blocks -w 600 -h 400 -noise -edge
```

![Sample noise and edge](../samples/blocks_noise_edge_w600x400.png)
