package main

import (
	"errors"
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

	if err := run(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func (c Config) validate() error {
	switch {
	case c.Quality < 1 || c.Quality > 100:
		return errors.New("--quality must be between 1 and 100")
	case c.TargetSize < 1:
		return errors.New("--target-size must be at least 1")
	case c.MaxWidth < 1:
		return errors.New("--max-width must be at least 1")
	case c.WhitespaceV < 0 || c.WhitespaceH < 0:
		return errors.New("--whitespace-v and --whitespace-h must not be negative")
	case c.WhitespaceV*2 >= c.TargetSize:
		return errors.New("--whitespace-v must be less than half of --target-size")
	}
	return nil
}

func run(cfg Config) error {
	if err := cfg.validate(); err != nil {
		return err
	}
	if err := exporter.EnsureNoTiles(cfg.Output); err != nil {
		return err
	}

	fmt.Printf("Scanning %s for images...\n", cfg.Input)
	paths, err := scanner.ScanDirectory(cfg.Input)
	if err != nil {
		return fmt.Errorf("scanning directory: %w", err)
	}
	fmt.Printf("Found %d images\n", len(paths))

	if len(paths) == 0 {
		fmt.Println("No images found")
		return nil
	}

	fmt.Println("Loading images...")
	images, err := loader.LoadImages(paths)
	if err != nil {
		return fmt.Errorf("loading images: %w", err)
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
		return fmt.Errorf("stitching images: %w", err)
	}

	fmt.Println("Adjusting and cutting into tiles...")
	result := &stitcher.StitchResult{
		Canvas: nil,
		Rows:   rows,
	}
	tiles, err := cutter.AdjustAndCut(result, cfg.WhitespaceH, cfg.WhitespaceV, cfg.TargetSize)
	if err != nil {
		return fmt.Errorf("cutting tiles: %w", err)
	}
	fmt.Printf("Created %d tiles\n", len(tiles))

	fmt.Printf("Exporting to %s...\n", cfg.Output)
	if err := exporter.ExportMultipleJPEG(tiles, cfg.Output, cfg.Quality); err != nil {
		return fmt.Errorf("exporting: %w", err)
	}

	fmt.Println("Done!")
	return nil
}
