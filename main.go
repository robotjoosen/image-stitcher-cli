package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	"image-stitcher/internal/cutter"
	"image-stitcher/internal/exporter"
	"image-stitcher/internal/layout"
	"image-stitcher/internal/loader"
	"image-stitcher/internal/scanner"
)

const (
	DefaultWhitespaceV = 20
	DefaultWhitespaceH = 20
	DefaultMaxWidth    = 21600
	DefaultTargetSize  = 1080
	DefaultQuality     = 90
)

// ratioNames lists the ratios in the order shown in messages.
var ratioNames = []string{"square", "portrait", "tall", "landscape", "story"}

var ratios = map[string][2]int{
	"square":    {1, 1},
	"portrait":  {4, 5},
	"tall":      {3, 4},
	"landscape": {191, 100},
	"story":     {9, 16},
}

// TileHeight is the height of a tile; a height that is not whole is rounded up.
func (c Config) TileHeight() int {
	r, ok := ratios[c.Ratio]
	if !ok {
		panic(fmt.Sprintf("TileHeight: ratio %q is not valid; validate the Config first", c.Ratio))
	}
	return (c.TargetSize*r[1] + r[0] - 1) / r[0]
}

const (
	ModeFlow   = "flow"
	ModeSingle = "single"
)

type Config struct {
	Mode        string
	Input       string
	Output      string
	WhitespaceV int
	WhitespaceH int
	MaxWidth    int
	TargetSize  int
	Ratio       string
	Quality     int
}

func main() {
	var cfg Config
	flag.StringVar(&cfg.Input, "input", "", "Directory containing source images (required)")
	flag.StringVar(&cfg.Output, "output", "./export", "Directory for exported tiles")
	flag.StringVar(&cfg.Mode, "mode", ModeFlow, "Layout: flow (images run on across tiles) or single (one whole image per tile)")
	flag.IntVar(&cfg.WhitespaceV, "whitespace-v", DefaultWhitespaceV, "Vertical padding in pixels (top/bottom)")
	flag.IntVar(&cfg.WhitespaceH, "whitespace-h", DefaultWhitespaceH, "Horizontal padding in pixels (between images and at row ends)")
	flag.IntVar(&cfg.MaxWidth, "max-width", DefaultMaxWidth, "Maximum width of stitched canvas (0: one row, however wide)")
	flag.IntVar(&cfg.TargetSize, "target-size", DefaultTargetSize, "Width of output tiles")
	flag.StringVar(&cfg.Ratio, "ratio", "square", "Tile shape: "+strings.Join(ratioNames, ", "))
	flag.IntVar(&cfg.Quality, "quality", DefaultQuality, "JPEG quality (1-100)")
	var sizes string
	flag.StringVar(&sizes, "analyse", "", "Print the plan as JSON for photo sizes like 6000x4000,4000x6000, without making tiles")
	flag.Parse()

	analysing := false
	flag.Visit(func(f *flag.Flag) { analysing = analysing || f.Name == "analyse" })
	if analysing {
		if err := analyse(cfg, sizes, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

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
	if c.Quality < 1 || c.Quality > 100 {
		return errors.New("--quality must be between 1 and 100")
	}
	return c.validateLayout()
}

// validateLayout checks the options that the layout uses.
func (c Config) validateLayout() error {
	switch {
	case c.Mode != ModeFlow && c.Mode != ModeSingle:
		return errors.New("--mode must be flow or single")
	case !validRatio(c.Ratio):
		return fmt.Errorf("--ratio %q is unknown, use one of: %s", c.Ratio, strings.Join(ratioNames, ", "))
	case c.TargetSize < 1:
		return errors.New("--target-size must be at least 1")
	case c.MaxWidth < 0:
		return errors.New("--max-width must be 0 or more")
	case c.WhitespaceV < 0 || c.WhitespaceH < 0:
		return errors.New("--whitespace-v and --whitespace-h must not be negative")
	case c.WhitespaceV*2 >= c.TileHeight():
		return errors.New("--whitespace-v must be less than half of the tile height")
	case c.Mode == ModeSingle && c.WhitespaceH*2 >= c.TargetSize:
		return errors.New("--whitespace-h must be less than half of --target-size in single mode")
	}
	return nil
}

func validRatio(name string) bool {
	_, ok := ratios[name]
	return ok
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

	sizes := make([]layout.Size, len(paths))
	for i, path := range paths {
		w, h, err := loader.Size(path)
		if err != nil {
			return fmt.Errorf("loading %s: %w", path, err)
		}
		sizes[i] = layout.Size{W: w, H: h}
	}
	plan := layout.Compute(sizes, cfg.layoutParams())
	tileHeight := cfg.TileHeight()

	fmt.Println("Scaling images and cutting into tiles...")
	if cfg.Mode == ModeSingle {
		for i, path := range paths {
			img, err := loader.LoadImage(path)
			if err != nil {
				return fmt.Errorf("loading %s: %w", path, err)
			}
			tile := cutter.SingleTile(img, cfg.WhitespaceH, cfg.WhitespaceV, cfg.TargetSize, tileHeight)
			if err := exporter.ExportFrom([]image.Image{tile}, i, cfg.Output, cfg.Quality); err != nil {
				return fmt.Errorf("exporting: %w", err)
			}
		}
	} else {
		for _, row := range plan.Rows {
			canvas := cutter.NewCanvas(row.Tiles, cfg.TargetSize, tileHeight)
			for i := row.Start; i < row.End; i++ {
				img, err := loader.LoadImage(paths[i])
				if err != nil {
					return fmt.Errorf("loading %s: %w", paths[i], err)
				}
				cutter.Place(canvas, img, plan.Photos[i], row.FirstTile*cfg.TargetSize)
			}
			tiles := cutter.Tiles(canvas, cfg.TargetSize, tileHeight)
			if err := exporter.ExportFrom(tiles, row.FirstTile, cfg.Output, cfg.Quality); err != nil {
				return fmt.Errorf("exporting: %w", err)
			}
		}
	}
	fmt.Printf("Created %d tiles in %s\n", plan.Tiles, cfg.Output)

	fmt.Println("Done!")
	return nil
}

func (c Config) layoutParams() layout.Params {
	maxWidth := c.MaxWidth
	if maxWidth == 0 {
		maxWidth = math.MaxInt
	}
	return layout.Params{
		Single:      c.Mode == ModeSingle,
		WhitespaceH: c.WhitespaceH,
		WhitespaceV: c.WhitespaceV,
		MaxWidth:    maxWidth,
		TileWidth:   c.TargetSize,
		TileHeight:  c.TileHeight(),
	}
}

func parseSizes(list string) ([]layout.Size, error) {
	if list == "" {
		return nil, errors.New("--analyse needs at least one size like 6000x4000")
	}
	var sizes []layout.Size
	for _, part := range strings.Split(list, ",") {
		if strings.ContainsAny(part, " \t") {
			return nil, fmt.Errorf("size %q has a space: spaces are not allowed in the list, write it like 6000x4000,4000x6000", part)
		}
		w, h, ok := strings.Cut(part, "x")
		wn, werr := strconv.ParseUint(w, 10, 31)
		hn, herr := strconv.ParseUint(h, 10, 31)
		if !ok || werr != nil || herr != nil || wn == 0 || hn == 0 || strings.ContainsAny(w+h, "+-") {
			return nil, fmt.Errorf("size %q is not two positive whole numbers joined by x, like 6000x4000", part)
		}
		sizes = append(sizes, layout.Size{W: int(wn), H: int(hn)})
	}
	return sizes, nil
}

type planPhoto struct {
	X          int `json:"x"`
	Y          int `json:"y"`
	Width      int `json:"width"`
	Height     int `json:"height"`
	CropTop    int `json:"crop_top"`
	CropBottom int `json:"crop_bottom"`
}

type planOutput struct {
	TileWidth  int         `json:"tile_width"`
	TileHeight int         `json:"tile_height"`
	Tiles      int         `json:"tiles"`
	Photos     []planPhoto `json:"photos"`
}

// analyse writes the plan for the given sizes to out. It touches no files;
// --input, --output and --quality are not used.
func analyse(cfg Config, list string, out io.Writer) error {
	if err := cfg.validateLayout(); err != nil {
		return err
	}
	sizes, err := parseSizes(list)
	if err != nil {
		return err
	}
	plan := layout.Compute(sizes, cfg.layoutParams())
	res := planOutput{TileWidth: cfg.TargetSize, TileHeight: cfg.TileHeight(), Tiles: plan.Tiles, Photos: []planPhoto{}}
	for _, p := range plan.Photos {
		res.Photos = append(res.Photos, planPhoto(p))
	}
	data, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "%s\n", data)
	return err
}
