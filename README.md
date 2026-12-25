# Image Stitcher CLI

A Go CLI tool that scans a directory for images, stitches them into a flowing grid with white padding, then exports 1080x1080px JPEG tiles.

## Features

- Scan directory for common image formats (JPEG, PNG, GIF, TIFF)
- Resize images to uniform height with proportional width
- Stitch images into rows with configurable white space padding
- Width adjustment: fits all images in a row proportionally so every exported tile is exactly 1080x1080px
- Export as high-quality JPEG

## Usage

```bash
./image-stitcher --input /path/to/images --output /path/to/export [options]
```

## Options

| Flag | Default | Description |
|------|---------|-------------|
| `--input` | (required) | Directory containing source images |
| `--output` | `./export` | Directory for exported tiles |
| `--whitespace-v` | `20` | Vertical padding in pixels (top and bottom of each tile) |
| `--whitespace-h` | `20` | Horizontal padding in pixels (between images and at both ends of a row) |
| `--max-width` | `21600` | Maximum width of stitched canvas (20 tiles) |
| `--target-size` | `1080` | Size of output squares |
| `--quality` | `90` | JPEG quality (1-100) |

## Example

```bash
./image-stitcher --input ./photos --output ./tiles --whitespace-v 30 --whitespace-h 15 --quality 95
```

## How It Works

1. **Scan**: Recursively finds all supported image files, skipping hidden files and folders
2. **Resize**: Each image is resized to height = target size - (2 × vertical whitespace), maintaining aspect ratio
3. **Stitch**: Images flow left-to-right, wrapping to new rows when max width would be exceeded
4. **Adjust**: Each row is widened to the next multiple of the target size. All images in the row are scaled up by the same factor to fill that width, then cropped at the top and bottom to the available height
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

The tool supports JPEG, PNG, GIF, and TIFF.

WebP and BMP are not supported yet. The scanner does pick up `.webp` and `.bmp` files, and the run stops with an error when it tries to load one, so keep them out of the input directory.
