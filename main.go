package main

import (
	"flag"
	"fmt"
	"os"
)

const (
	DefaultWhitespace = 10
	DefaultMaxWidth   = 21600
	DefaultTargetSize = 1080
)

type Config struct {
	Input      string
	Output     string
	Whitespace int
	MaxWidth   int
	TargetSize int
}

func main() {
	var cfg Config
	flag.StringVar(&cfg.Input, "input", "", "Directory containing source images (required)")
	flag.StringVar(&cfg.Output, "output", "./export", "Directory for 1080x1080 exports")
	flag.IntVar(&cfg.Whitespace, "whitespace", DefaultWhitespace, "Padding in pixels around each image")
	flag.IntVar(&cfg.MaxWidth, "max-width", DefaultMaxWidth, "Maximum width of stitched canvas")
	flag.IntVar(&cfg.TargetSize, "target-size", DefaultTargetSize, "Size of output squares")
	flag.Parse()

	if cfg.Input == "" {
		fmt.Fprintln(os.Stderr, "Error: --input is required")
		flag.Usage()
		os.Exit(1)
	}

	fmt.Printf("Config: %+v\n", cfg)
}
