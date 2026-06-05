# Image Stitcher CLI

A Go CLI tool that scans a directory for images, stitches them into a flowing grid with white padding, then exports 1080x1080px JPEG tiles.

## Features

- Scan directory for common image formats (JPEG, PNG, GIF)
- Resize images to uniform height with proportional width
- Stitch images into rows with configurable white space padding
- Smart width adjustment: crops widest 30% of images in each row proportionally to ensure every exported tile is exactly 1080x1080px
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
| `--whitespace` | `10` | Padding in pixels around each image |
| `--max-width` | `21600` | Maximum width of stitched canvas (20 tiles) |
| `--target-size` | `1080` | Size of output squares |
| `--quality` | `90` | JPEG quality (1-100) |

## Example

```bash
./image-stitcher --input ./photos --output ./tiles --whitespace 15 --quality 95
```

## How It Works

1. **Scan**: Recursively finds all supported image files (JPEG, PNG, GIF)
2. **Resize**: Each image is resized to height = 1080 - (2 × whitespace), maintaining aspect ratio
3. **Stitch**: Images flow left-to-right, wrapping to new rows when max width would be exceeded
4. **Adjust**: For each row, if the width isn't a multiple of 1080px, the widest 30% of images are cropped proportionally
5. **Export**: The canvas is cut into 1080x1080 tiles and saved as JPEGs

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

The tool supports JPEG, PNG, and GIF out of the box. For TIFF, WebP, and BMP support, you would need to add the `golang.org/x/image` package.
