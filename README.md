# Image Stitcher CLI

A Go CLI tool that scans a directory for images, stitches them into a flowing grid with white padding, then exports 1080x1080px JPEG tiles.

## Features

- Scan directory for common image formats (JPEG, PNG, GIF, TIFF, WebP, BMP)
- Resize images to uniform height with proportional width
- Stitch images into rows with configurable white space padding
- Width adjustment: scales rows slightly, or centers short rows, so every exported tile is exactly 1080x1080px
- Export as high-quality JPEG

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
| `--whitespace-v` | `20` | Vertical padding in pixels (top and bottom of each tile) |
| `--whitespace-h` | `20` | Horizontal padding in pixels (between images and at both ends of a row) |
| `--max-width` | `21600` | Maximum width of a row (20 tiles). Only used in `flow` mode |
| `--target-size` | `1080` | Size of output squares |
| `--quality` | `90` | JPEG quality (1-100) |

## Modes

- **`flow`** (default): images sit side by side in long rows with the same padding between them, and run on from one tile to the next.
- **`single`**: every image gets its own tile. It is resized to fit inside the padding without cropping, and centered on white. `--whitespace-h` and `--whitespace-v` set the minimum white space at the sides and at the top and bottom.

## Example

```bash
./image-stitcher --input ./photos --output ./tiles --whitespace-v 30 --whitespace-h 15 --quality 95
./image-stitcher --input ./photos --output ./singles --mode single --whitespace-v 60 --whitespace-h 60
```

## How It Works

These steps describe `flow` mode. In `single` mode, steps 2 to 4 are replaced by fitting each image into its own tile.

1. **Scan**: Recursively finds all supported image files, skipping hidden files and folders
2. **Resize**: Each image is resized to height = target size - (2 × vertical whitespace), maintaining aspect ratio. JPEG and TIFF images are first rotated according to their EXIF orientation
3. **Stitch**: Images flow left-to-right, wrapping to new rows when max width would be exceeded
4. **Adjust**: Each row must fill a whole number of tiles. If that takes at most 10% extra image width, all images in the row are scaled up by the same factor and cropped slightly at the top and bottom. Otherwise the row keeps its size and is centered with extra white space on both ends
5. **Export**: Each row is cut into square tiles (1080x1080 by default) and saved as `export_0000.jpg`, `export_0001.jpg`, and so on

## Building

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
