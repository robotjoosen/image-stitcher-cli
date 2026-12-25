package main

import (
	"flag"
	"fmt"
	"image"
	"os"

	"image-stitcher/internal/cutter"
	"image-stitcher/internal/exporter"
	"image-stitcher/internal/loader"
	"image-stitcher/internal/resizer"
	"image-stitcher/internal/scanner"
	"image-stitcher/internal/stitcher"
)

const (
	DefaultWhitespaceV = 20
	DefaultWhitespaceH = 20
	DefaultMaxWidth    = 21600
	DefaultTargetSize  = 1080
	DefaultQuality     = 90
)

type Config struct {
	Input       string
	Output      string
	WhitespaceV int
	WhitespaceH int
	MaxWidth    int
	TargetSize  int
	Quality     int
}

func main() {
	var cfg Config
	flag.StringVar(&cfg.Input, "input", "", "Directory containing source images (required)")
	flag.StringVar(&cfg.Output, "output", "./export", "Directory for 1080x1080 exports")
	flag.IntVar(&cfg.WhitespaceV, "whitespace-v", DefaultWhitespaceV, "Vertical padding in pixels (top/bottom)")
	flag.IntVar(&cfg.WhitespaceH, "whitespace-h", DefaultWhitespaceH, "Horizontal padding in pixels (left/right)")
	flag.IntVar(&cfg.MaxWidth, "max-width", DefaultMaxWidth, "Maximum width of stitched canvas")
	flag.IntVar(&cfg.TargetSize, "target-size", DefaultTargetSize, "Size of output squares")
	flag.IntVar(&cfg.Quality, "quality", DefaultQuality, "JPEG quality (1-100)")
	flag.Parse()

	if cfg.Input == "" {
		fmt.Fprintln(os.Stderr, "Error: --input is required")
		flag.Usage()
		os.Exit(1)
	}

	if cfg.Quality < 1 || cfg.Quality > 100 {
		fmt.Fprintln(os.Stderr, "Error: --quality must be between 1 and 100")
		os.Exit(1)
	}

	fmt.Printf("Scanning %s for images...\n", cfg.Input)
	paths, err := scanner.ScanDirectory(cfg.Input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error scanning directory: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Found %d images\n", len(paths))

	if len(paths) == 0 {
		fmt.Println("No images found")
		os.Exit(0)
	}

	fmt.Println("Loading images...")
	images, err := loader.LoadImages(paths)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading images: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Resizing images...")
	targetHeight := cfg.TargetSize - (cfg.WhitespaceV * 2)
	resized := make([]image.Image, len(images))
	for i, img := range images {
		resized[i] = resizer.ResizeToHeight(img, targetHeight)
	}

	fmt.Println("Stitching images...")
	_, rows, err := stitcher.StitchImages(resized, cfg.WhitespaceH, cfg.MaxWidth, targetHeight)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error stitching images: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Adjusting and cutting into tiles...")
	result := &stitcher.StitchResult{
		Canvas: nil,
		Rows:   rows,
	}
	tiles, err := cutter.AdjustAndCut(result, cfg.WhitespaceH, cfg.WhitespaceV, cfg.TargetSize)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error cutting tiles: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Created %d tiles\n", len(tiles))

	fmt.Printf("Exporting to %s...\n", cfg.Output)
	if err := exporter.ExportMultipleJPEG(tiles, cfg.Output, cfg.Quality); err != nil {
		fmt.Fprintf(os.Stderr, "Error exporting: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Done!")
}
