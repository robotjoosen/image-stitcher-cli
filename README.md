# Image Stitcher CLI

A Go CLI tool that scans a directory for images, stitches them into a flowing grid with white padding, then exports 1080x1080px JPEG tiles.

## Features

- Scan directory for common image formats (JPEG, PNG, GIF, TIFF, WebP, BMP)
- Resize images to uniform height with proportional width
- Stitch images into rows with configurable white space padding
- Width adjustment: scales the images in each row so every exported tile is exactly 1080x1080px
- Export as high-quality JPEG

## Installation

Download the file for your system from the [latest release](https://github.com/robotjoosen/image-stitcher-cli/releases/latest):

| System | File ends in |
|--------|--------------|
| macOS, Apple silicon | `darwin-arm64.tar.gz` |
| macOS, Intel | `darwin-amd64.tar.gz` |
| Linux, x86-64 | `linux-amd64.tar.gz` |
| Linux, arm64 | `linux-arm64.tar.gz` |
| Windows, x86-64 | `windows-amd64.zip` |

On macOS and Linux, unpack it and check that it runs. For example, for v1.0.1 on Apple silicon:

```bash
tar -xzf image-stitcher-v1.0.1-darwin-arm64.tar.gz
cd image-stitcher-v1.0.1-darwin-arm64
./image-stitcher --help
```

To run `image-stitcher` from any folder, move it to a directory on your `PATH`:

```bash
sudo mkdir -p /usr/local/bin
sudo mv image-stitcher /usr/local/bin/
```

On Windows, unpack the zip file, open a terminal in the unpacked folder, and run `.\image-stitcher.exe --help`.

The binaries are not signed by Apple or Microsoft. If macOS blocks the tool, run `xattr -d com.apple.quarantine image-stitcher` in the unpacked folder. Windows may show a SmartScreen warning.

To check a download, get the matching `.sha256` file as well and run `shasum -a 256 -c <file>.sha256` in the same folder.

For other systems, see [Building](#building).

## Usage

```bash
./image-stitcher --input /path/to/images --output /path/to/export [options]
```

## Options

| Flag | Default | Description |
|------|---------|-------------|
| `--input` | (required) | Directory containing source images |
| `--output` | `./export` | Directory for exported tiles. Must not contain `export_*.jpg` files from an earlier run |
| `--mode` | `flow` | `flow` or `single`, see [Modes](#modes) |
| `--whitespace-v` | `20` | Vertical padding in pixels (top and bottom of each tile). Must be less than half of the tile height |
| `--whitespace-h` | `20` | Horizontal padding in pixels (between images and at both ends of a row) |
| `--max-width` | `21600` | Maximum width of a row (20 tiles), counting the white between the photos and at both ends. `0` keeps all photos in one row, however wide. Only used in `flow` mode |
| `--target-size` | `1080` | Width of a tile in pixels |
| `--ratio` | `square` | Shape of a tile: `square` (1:1), `portrait` (4:5), `tall` (3:4), `landscape` (1.91:1) or `story` (9:16). The height follows from the width and is rounded up when it is not whole: 1080 wide in `landscape` is 566 high |
| `--quality` | `90` | JPEG quality (1-100) |
| `--analyse` | (off) | Photo sizes, like `6000x4000,4000x6000`. Prints the plan as JSON and makes nothing, see [Analyse](#analyse) |

## Modes

- **`flow`** (default): images sit side by side in long rows with the same padding between them, and run on from one tile to the next. A photo that is wider than high is on at most two tiles, any other photo on one.
- **`single`**: every image gets its own tile. It is resized to fit inside the padding without cropping, and centered on white. `--whitespace-h` and `--whitespace-v` set the minimum white space at the sides and at the top and bottom.

## Example

```bash
./image-stitcher --input ./photos --output ./tiles --whitespace-v 30 --whitespace-h 15 --quality 95
./image-stitcher --input ./photos --output ./singles --mode single --whitespace-v 60 --whitespace-h 60
```

## Analyse

`--analyse` takes the sizes of the photos, in order, and prints how many tiles they take and where each photo lands, as JSON. It reads no photos and writes no files, so it answers at once. `--input`, `--output` and `--quality` are ignored. The layout options (`--mode`, `--ratio`, `--target-size`, `--whitespace-h`, `--whitespace-v`, `--max-width`) work as in a run, and a run gives exactly this plan.

```bash
./image-stitcher --analyse 6000x4000,4000x6000 --ratio portrait --max-width 0
```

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

`x`, `y`, `width` and `height` are in pixels on the strip of all tiles side by side; cuts fall at every multiple of `tile_width`. `crop_top` and `crop_bottom` are the pixels cut off at the scaled size. The format is in [docs/plan.schema.json](docs/plan.schema.json).

## How It Works

These steps describe `flow` mode. In `single` mode, steps 2 to 4 are replaced by fitting each image into its own tile.

1. **Scan**: Recursively finds all supported image files, skipping hidden files and folders
2. **Plan**: The size of every image is read first, after its EXIF orientation (JPEG and TIFF). From the sizes the layout is worked out: images are scaled to height = tile height - (2 × vertical whitespace), flow left-to-right, and wrap to a new row when max width would be exceeded. This is the plan that `--analyse` prints
3. **Fit**: Each row is divided into groups of photos that fill whole tiles, so that no wide photo is on more than two tiles and no other photo on more than one. Of the ways to do that, the one that crops least is used. The photos of a group are widened by the same factor and cropped at the top and bottom, so the padding stays the same. A photo that is too wide for its tiles, like a panorama, is kept whole and gets more white above and below. Use `single` mode to keep every image whole
4. **Scale**: Each image is scaled once, from the original to its final size, and drawn on its row, one image and one group at a time to keep memory low
5. **Export**: Each group is cut into square tiles (1080x1080 by default) and saved as `export_0000.jpg`, `export_0001.jpg`, and so on

## Building

Building from source requires [Go](https://go.dev/dl/) 1.25.4 or newer.

```bash
go build -o image-stitcher .
```

## Testing

```bash
go test ./...
```

## Architecture

```
image-stitcher/
├── main.go                    # CLI entry point, argument parsing
├── internal/
│   ├── scanner/               # Discover image files
│   ├── loader/                # Load images from disk
│   ├── resizer/               # Resize images to uniform height
│   ├── stitcher/              # Arrange images in rows with padding
│   ├── cutter/                # Split canvas into tiles + width adjustment
│   └── exporter/              # Write JPEG files
└── go.mod
```

## Note on Image Formats

The tool supports JPEG, PNG, GIF, TIFF, WebP, and BMP.
