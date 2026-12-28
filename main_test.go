package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"image-stitcher/internal/layout"
)

func testConfig(t *testing.T) Config {
	t.Helper()
	return Config{
		Input:       t.TempDir(),
		Output:      filepath.Join(t.TempDir(), "out"),
		WhitespaceV: 4,
		WhitespaceH: 4,
		MaxWidth:    400,
		TargetSize:  100,
		Quality:     90,
		Mode:        ModeFlow,
		Ratio:       "square",
	}
}

func writePNG(t *testing.T, path string, width, height int, fill color.Color) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), image.NewUniform(fill), image.Point{}, draw.Src)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeInputs(t *testing.T, dir string) {
	t.Helper()
	writePNG(t, filepath.Join(dir, "a.png"), 300, 200, color.RGBA{200, 0, 0, 255})
	writePNG(t, filepath.Join(dir, "b.png"), 200, 300, color.RGBA{0, 200, 0, 255})
	writePNG(t, filepath.Join(dir, "c.png"), 300, 200, color.RGBA{0, 0, 200, 255})
}

func readDir(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[entry.Name()] = data
	}
	return files
}

func TestRunCurrentDirectoryAsInput(t *testing.T) {
	cfg := testConfig(t)
	writeInputs(t, cfg.Input)
	t.Chdir(cfg.Input)
	cfg.Input = "."

	if err := run(cfg); err != nil {
		t.Fatal(err)
	}
	if len(readDir(t, cfg.Output)) == 0 {
		t.Error("no tiles exported")
	}
}

func TestRunRefusesOutputWithExistingTiles(t *testing.T) {
	cfg := testConfig(t)
	writeInputs(t, cfg.Input)
	if err := os.MkdirAll(cfg.Output, 0o755); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(cfg.Output, "export_0099.jpg")
	if err := os.WriteFile(old, []byte("old tile"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := run(cfg); err == nil {
		t.Error("expected an error for an output directory with existing tiles")
	}
	if files := readDir(t, cfg.Output); len(files) != 1 || string(files["export_0099.jpg"]) != "old tile" {
		t.Errorf("output directory was changed: %d files", len(files))
	}
}

func TestRunRejectsInvalidOptions(t *testing.T) {
	tests := map[string]func(*Config){
		"zero target size":                   func(c *Config) { c.TargetSize = 0 },
		"negative target size":               func(c *Config) { c.TargetSize = -1 },
		"negative max width":                 func(c *Config) { c.MaxWidth = -1 },
		"negative vertical space":            func(c *Config) { c.WhitespaceV = -1 },
		"negative horizontal space":          func(c *Config) { c.WhitespaceH = -1 },
		"vertical space fills tile":          func(c *Config) { c.WhitespaceV = c.TargetSize / 2 },
		"quality below the minimum":          func(c *Config) { c.Quality = 0 },
		"unknown mode":                       func(c *Config) { c.Mode = "other" },
		"horizontal space fills single tile": func(c *Config) { c.Mode = ModeSingle; c.WhitespaceH = c.TargetSize / 2 },
		"quality above the maximum":          func(c *Config) { c.Quality = 101 },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			cfg := testConfig(t)
			writeInputs(t, cfg.Input)
			change(&cfg)
			if err := run(cfg); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func TestRunIsDeterministic(t *testing.T) {
	cfg := testConfig(t)
	writeInputs(t, cfg.Input)

	var first map[string][]byte
	for i := range 5 {
		cfg.Output = filepath.Join(t.TempDir(), "out")
		if err := run(cfg); err != nil {
			t.Fatal(err)
		}
		tiles := readDir(t, cfg.Output)
		if i == 0 {
			first = tiles
			continue
		}
		if len(tiles) != len(first) {
			t.Fatalf("run %d: %d tiles, want %d", i, len(tiles), len(first))
		}
		for name, data := range first {
			if !bytes.Equal(tiles[name], data) {
				t.Errorf("run %d: %s differs from the first run", i, name)
			}
		}
	}
}

func assertLayout(t *testing.T, path string, wantBlack func(x, y int) bool) {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	img, err := jpeg.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds() != image.Rect(0, 0, 100, 100) {
		t.Fatalf("bounds = %v, want 100x100", img.Bounds())
	}
	for y := range 100 {
		for x := range 100 {
			black := color.GrayModel.Convert(img.At(x, y)).(color.Gray).Y < 128
			if black != wantBlack(x, y) {
				t.Fatalf("pixel (%d,%d): black = %v, want %v", x, y, black, !black)
			}
		}
	}
}

func TestRunWhitespaceLayout(t *testing.T) {
	for name, width := range map[string]int{"exact fit": 44, "widened to fit": 42} {
		t.Run(name, func(t *testing.T) {
			cfg := testConfig(t)
			cfg.Quality = 100
			writePNG(t, filepath.Join(cfg.Input, "a.png"), width, 92, color.Black)
			writePNG(t, filepath.Join(cfg.Input, "b.png"), width, 92, color.Black)
			if err := run(cfg); err != nil {
				t.Fatal(err)
			}
			assertLayout(t, filepath.Join(cfg.Output, "export_0000.jpg"), func(x, y int) bool {
				return y >= 4 && y < 96 && (x >= 4 && x < 48 || x >= 52 && x < 96)
			})
		})
	}
}

func TestRunFlowModeFillsShortRow(t *testing.T) {
	cfg := testConfig(t)
	cfg.Quality = 100
	writePNG(t, filepath.Join(cfg.Input, "a.png"), 40, 92, color.Black)
	if err := run(cfg); err != nil {
		t.Fatal(err)
	}
	assertLayout(t, filepath.Join(cfg.Output, "export_0000.jpg"), func(x, y int) bool {
		return y >= 4 && y < 96 && x >= 4 && x < 96
	})
}

func TestRunSingleModePutsEachImageInItsOwnTile(t *testing.T) {
	cfg := testConfig(t)
	cfg.Mode = ModeSingle
	cfg.Quality = 100
	cfg.WhitespaceH = 10
	writePNG(t, filepath.Join(cfg.Input, "a.png"), 400, 200, color.Black)
	writePNG(t, filepath.Join(cfg.Input, "b.png"), 100, 200, color.Black)
	writePNG(t, filepath.Join(cfg.Input, "c.png"), 20, 23, color.Black)
	if err := run(cfg); err != nil {
		t.Fatal(err)
	}

	wants := map[string]image.Rectangle{
		"export_0000.jpg": image.Rect(10, 30, 90, 70),
		"export_0001.jpg": image.Rect(27, 4, 73, 96),
		"export_0002.jpg": image.Rect(10, 4, 90, 96),
	}
	if got := len(readDir(t, cfg.Output)); got != len(wants) {
		t.Errorf("tiles = %d, want %d", got, len(wants))
	}
	for name, want := range wants {
		assertLayout(t, filepath.Join(cfg.Output, name), func(x, y int) bool {
			return image.Pt(x, y).In(want)
		})
	}
}

func tileSizes(t *testing.T, dir string) map[string]image.Point {
	t.Helper()
	sizes := map[string]image.Point{}
	for name, data := range readDir(t, dir) {
		img, err := jpeg.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		sizes[name] = img.Bounds().Size()
	}
	return sizes
}

func TestRunRatio(t *testing.T) {
	tests := map[string]int{"square": 1080, "portrait": 1350, "tall": 1440, "landscape": 566, "story": 1920}
	for ratio, height := range tests {
		for _, mode := range []string{ModeFlow, ModeSingle} {
			t.Run(ratio+"/"+mode, func(t *testing.T) {
				cfg := testConfig(t)
				cfg.TargetSize, cfg.WhitespaceV, cfg.WhitespaceH, cfg.MaxWidth = 1080, 20, 20, 21600
				cfg.Ratio, cfg.Mode = ratio, mode
				writePNG(t, filepath.Join(cfg.Input, "a.png"), 40, 60, color.Black)
				if err := run(cfg); err != nil {
					t.Fatal(err)
				}
				sizes := tileSizes(t, cfg.Output)
				if len(sizes) == 0 {
					t.Fatal("no tiles")
				}
				for name, size := range sizes {
					if size != image.Pt(1080, height) {
						t.Errorf("%s = %v, want 1080x%d", name, size, height)
					}
				}
			})
		}
	}
}

func TestRunOneRow(t *testing.T) {
	cfg := testConfig(t)
	cfg.TargetSize, cfg.WhitespaceV, cfg.WhitespaceH = 1080, 20, 20
	cfg.Ratio = "portrait"
	cfg.MaxWidth = 0
	for i := range 4 {
		writePNG(t, filepath.Join(cfg.Input, string(rune('a'+i))+".png"), 60, 40, color.Black)
	}
	if err := run(cfg); err != nil {
		t.Fatal(err)
	}
	// 4 photos of 3:2 at height 1310 are 1965 wide each: 4*1965+5*20 = 7960 px, 8 tiles in one row.
	if got := len(readDir(t, cfg.Output)); got != 8 {
		t.Errorf("tiles = %d, want 8 in one row", got)
	}
}

func TestRunRejectsPaddingWithoutRoom(t *testing.T) {
	cfg := testConfig(t)
	cfg.TargetSize, cfg.Ratio, cfg.WhitespaceV = 1080, "portrait", 675
	err := run(cfg)
	if err == nil || !strings.Contains(err.Error(), "--whitespace-v") {
		t.Fatalf("err = %v, want one naming --whitespace-v", err)
	}
	cfg.WhitespaceV = 674
	if err := cfg.validate(); err != nil {
		t.Errorf("674 should fit: %v", err)
	}
}

func TestRunRejectsUnknownRatio(t *testing.T) {
	cfg := testConfig(t)
	cfg.Ratio = "panorama"
	err := run(cfg)
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, name := range []string{"square", "portrait", "tall", "landscape", "story"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("message %q lacks %s", err, name)
		}
	}
}

func TestRunRejectsEmptyRatio(t *testing.T) {
	cfg := testConfig(t)
	cfg.Ratio = ""
	err := run(cfg)
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, name := range ratioNames {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("message %q lacks %s", err, name)
		}
	}
}

func TestRunOneRowWide(t *testing.T) {
	cfg := testConfig(t)
	cfg.TargetSize, cfg.WhitespaceV, cfg.WhitespaceH = 108, 2, 2
	cfg.Ratio = "portrait"
	cfg.Quality = 50
	const photos = 12
	sizes := make([]layout.Size, photos)
	for i := range photos {
		writePNG(t, filepath.Join(cfg.Input, string(rune('a'+i))+".png"), 60, 40, color.Black)
		sizes[i] = layout.Size{W: 60, H: 40}
	}
	// Scaled to full height they are about 3:2 at 1310 px: 12 photos are far wider than 21600.
	big := cfg
	big.TargetSize, big.WhitespaceV, big.WhitespaceH = 1080, 20, 20

	slot := big.TileHeight() - 2*big.WhitespaceV
	widths := make([]int, photos)
	for i, sz := range sizes {
		widths[i] = layout.ScaledWidth(sz.W, sz.H, slot)
	}
	big.MaxWidth = 0
	if n := len(layout.Rows(widths, big.WhitespaceH, big.layoutParams().MaxWidth)); n != 1 {
		t.Fatalf("rows with --max-width 0 = %d, want 1", n)
	}
	one := layout.Compute(sizes, big.layoutParams())
	if w := one.Tiles * big.TargetSize; w <= DefaultMaxWidth {
		t.Fatalf("row is %d px, not wider than %d", w, DefaultMaxWidth)
	}
	big.MaxWidth = DefaultMaxWidth
	if n := len(layout.Rows(widths, big.WhitespaceH, big.layoutParams().MaxWidth)); n < 2 {
		t.Errorf("rows with the default --max-width = %d, want more than 1", n)
	}

	big.MaxWidth = 0
	big.Input, big.Output, big.Quality = cfg.Input, cfg.Output, 50
	if err := run(big); err != nil {
		t.Fatal(err)
	}
	if got := len(readDir(t, cfg.Output)); got != one.Tiles {
		t.Errorf("tiles = %d, want %d from one row", got, one.Tiles)
	}
}
