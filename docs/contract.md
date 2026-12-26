# Contract: running image-stitcher from another program

Status: **accepted**. Covers **v2.x**, from v2.0.0 on. Owner: this repository. A caller pins one release and relies on nothing that is not written here. A change that breaks this page is a major version.

## Versions

This page describes one major version at a time. For an older release, read the page at its tag.

| Release | Contract | What changed for a caller |
| --- | --- | --- |
| v2.0.0, 2026-12-26 | This page | Flow mode: a photo wider than high is on at most two tiles, any other photo on one. The same set can take a tile more than in v1.1.0. The order of the photos can change the number of tiles, so plan again after a change of order. A photo too wide for its tiles is whole. The options, the plan format and single mode are the same |
| v1.1.0, 2026-12-25 | [Page at v1.1.0](https://github.com/robotjoosen/image-stitcher-cli/blob/v1.1.0/docs/contract.md) | The first contract. New: `--ratio`, `--max-width 0` and `--analyse` |
| v1.0.x | None | |

A release that changes what a caller can rely on adds a row here, and a new major version also changes the status line. Both are in the pull request that makes the change.

## Who does what

| The caller | image-stitcher |
| --- | --- |
| Fetches the photos and makes them upright and sRGB | Scales, lays out, adds the white border, cuts |
| Sets the order through the file names | Follows byte order of the names |
| Knows Instagram: which ratio to use, the most images in a post | Reports how many tiles a set takes |
| Names, captions and packs the result | Writes numbered JPEGs |

image-stitcher ignores colour profiles. A photo that is not sRGB comes out with wrong colours, so converting is the caller's work.

## Make the tiles

```sh
image-stitcher --input IN --output OUT --mode flow --target-size 1080 --ratio portrait \
  --whitespace-h 20 --whitespace-v 20 --max-width 0 --quality 90
```

| Part | Agreement |
| --- | --- |
| `IN` | One folder with only the photos: `0001.jpg`, `0002.jpg`, ... Zero-padded to one length, so byte order is the wanted order. No subfolders |
| `OUT` | New or empty. The tool creates it |
| `--mode` | `flow`: one strip, cut into tiles. A photo wider than high is on at most two tiles, any other photo on one. Photos are scaled up to fill whole tiles and cropped evenly at the top and bottom; one too wide for its tiles is whole, with more white above and below. `single`: each photo whole and centred on its own tile |
| `--target-size` | Tile width, default 1080. The height follows from the ratio |
| `--ratio` | Shape of a tile: `square` (1:1, the default), `portrait` (4:5), `tall` (3:4), `landscape` (1.91:1) or `story` (9:16). At 1080 wide that is 1080, 1350, 1440, 566 or 1920 high; a height that is not whole is rounded up. Since v1.1.0 |
| `--whitespace-h`, `--whitespace-v` | White border in pixels, default 20 each. In flow the white between two photos is `--whitespace-h` once |
| `--max-width` | `0` keeps a flow run in one row, since v1.1.0. Always pass it for a post; the default 21600 starts a second row |
| Result | `OUT/export_0000.jpg`, `export_0001.jpg`, ...: sRGB JPEG, no EXIF, no profile, all of the same size |
| Exit code | `0`: every tile is written. Anything else: failed, the reason is the line on stderr that starts with `Error:`, and `OUT` can hold part of the tiles and must be thrown away |
| stdout | Progress for people. Do not read it |

The tool has no time limit and does not clean up when it is stopped: both are the caller's work. Small photos are enlarged.

**Memory.** The tool obeys Go's `GOMEMLIMIT`. With `GOMEMLIMIT=350MiB` a full post of 20 images from 24-megapixel photos fits in 512 MB.

## Plan without making anything

Since v1.1.0. Same layout options, with the sizes of the upright photos in order. No `--input` or `--output`.

```sh
image-stitcher --analyse 6000x4000,4000x6000 --mode flow --target-size 1080 --ratio portrait \
  --whitespace-h 20 --whitespace-v 20 --max-width 0
```

stdout is one JSON object that [plan.schema.json](plan.schema.json) describes, and nothing else:

```json
{
  "tile_width": 1080,
  "tile_height": 1350,
  "tiles": 3,
  "photos": [
    { "x": 20, "y": 20, "width": 2130, "height": 1310, "crop_top": 55, "crop_bottom": 55 },
    { "x": 2170, "y": 20, "width": 1050, "height": 1310, "crop_top": 132, "crop_bottom": 133 }
  ]
}
```

- `photos` has one entry per size, in the same order.
- `x`, `y`, `width` and `height` are the part of the photo you see, in pixels on the strip. Cuts are at every multiple of `tile_width`.
- `crop_top` and `crop_bottom` are the pixels cut off, at the scaled size. In single mode both are 0.
- For the same sizes and options, making the tiles gives exactly this result.
- A wrong size or option gives exit code 1 and an `Error:` line.
