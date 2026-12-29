# Camouflage from photos

## image (set using `-t image`, uses images in the `input` directory as reference)

GoCamo builds camouflage from a photo of the surroundings. The main colours are extracted from the photo and always come out the same for the same photo and settings. Set how many with `-k` (default 4).

There are three ways to use the photo:

| Options | Result |
| --- | --- |
| `-t image` | A simplified, blocky version of the photo itself |
| `-t image -style leaf` | The photo's colours drawn in a pattern type's style. Each colour covers as much of the pattern as it does of the photo |
| `-t image -style leaf -guided` | As above, and the photo also steers where each colour goes, without the scene being drawn |

Reference (source) photo:

![Sample Images](../input/photo_jungle.jpg)

```terminal
gocamo -t image -w 900 -h 900
```

Pattern result with default `-b 4` and 4 colors `k 4`:

![Sample Images](../samples/image_k4.png)

```terminal
gocamo -t image -w 900 -h 900 -b 10
```

Pattern result with `-b 10` and 4 colors:

![Sample Images](../samples/image_b10_k4.png)

```terminal
gocamo -t image -w 900 -h 900 -k 16
```

Pattern result with default `-b 4` and 16 colors `-k 16`:

![Sample Images](../samples/image_k16.png)

```terminal
gocamo -t image -w 900 -h 900 -b 10 -k 16
```

Pattern result with `-b 10` and 16 colors `-k 16`:

![Sample Images](../samples/image_b10_k16.png)

## Photo colours in a pattern style (`-style`, `-guided`)

`-style` accepts any pattern type, or `all` for one image per type. Without `-guided` the pattern has no fixed layout, which suits camouflage used anywhere in that environment. With `-guided`, light and dark areas loosely follow the photo.

```terminal
gocamo -t image -style leaf -w 600 -h 600
gocamo -t image -style leaf -guided -w 600 -h 600
gocamo -t image -style all -guided -w 600 -h 600
```

All samples use the reference photo above with the default 4 colours:

| Style | `-style` | `-style` with `-guided` |
| --- | --- | --- |
| woodland | ![woodland style](../samples/image_style_woodland.png) | ![woodland style guided](../samples/image_guided_woodland.png) |
| multicam | ![multicam style](../samples/image_style_multicam.png) | ![multicam style guided](../samples/image_guided_multicam.png) |
| blocks | ![blocks style](../samples/image_style_blocks.png) | ![blocks style guided](../samples/image_guided_blocks.png) |
| blob | ![blob style](../samples/image_style_blob.png) | ![blob style guided](../samples/image_guided_blob.png) |
| marpat | ![marpat style](../samples/image_style_marpat.png) | ![marpat style guided](../samples/image_guided_marpat.png) |
| fleck | ![fleck style](../samples/image_style_fleck.png) | ![fleck style guided](../samples/image_guided_fleck.png) |
| leaf | ![leaf style](../samples/image_style_leaf.png) | ![leaf style guided](../samples/image_guided_leaf.png) |
| tigerstripe | ![tigerstripe style](../samples/image_style_tigerstripe.png) | ![tigerstripe style guided](../samples/image_guided_tigerstripe.png) |
| dpm | ![dpm style](../samples/image_style_dpm.png) | ![dpm style guided](../samples/image_guided_dpm.png) |
| m90 | ![m90 style](../samples/image_style_m90.png) | ![m90 style guided](../samples/image_guided_m90.png) |
| frogskin | ![frogskin style](../samples/image_style_frogskin.png) | ![frogskin style guided](../samples/image_guided_frogskin.png) |
| chocolatechip | ![chocolatechip style](../samples/image_style_chocolatechip.png) | ![chocolatechip style guided](../samples/image_guided_chocolatechip.png) |
| vertikalka | ![vertikalka style](../samples/image_style_vertikalka.png) | ![vertikalka style guided](../samples/image_guided_vertikalka.png) |

Use `-r` to replace the photo's own colour balance. The ratios then apply from the photo's most common colour to its least common.
