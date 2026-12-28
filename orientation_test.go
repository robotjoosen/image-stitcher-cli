package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
)

// Four corner colours of the upright photo: top left, top right, bottom left,
// bottom right.
var cornerColors = [4]color.RGBA{
	{255, 0, 0, 255}, {0, 255, 0, 255}, {0, 0, 255, 255}, {255, 255, 0, 255},
}

const uprightSize = 40

// uprightColor gives the colour of the upright photo at (x, y): one colour for
// each quarter.
func uprightColor(x, y int) color.RGBA {
	i := 0
	if x >= uprightSize/2 {
		i++
	}
	if y >= uprightSize/2 {
		i += 2
	}
	return cornerColors[i]
}

// storedPhoto returns the JPEG of the photo as a camera saves it for the EXIF
// orientation o (1 to 8): the upright photo, turned the other way round, with
// the orientation in the file. The mappings are written here from the EXIF
// definition, so they do not depend on the program.
func storedPhoto(t *testing.T, o int) []byte {
	t.Helper()
	n := uprightSize
	// from maps a pixel of the stored photo to the upright pixel it shows.
	from := map[int]func(a, b int) (int, int){
		1: func(a, b int) (int, int) { return a, b },
		2: func(a, b int) (int, int) { return n - 1 - a, b },
		3: func(a, b int) (int, int) { return n - 1 - a, n - 1 - b },
		4: func(a, b int) (int, int) { return a, n - 1 - b },
		5: func(a, b int) (int, int) { return b, a },
		6: func(a, b int) (int, int) { return n - 1 - b, a },
		7: func(a, b int) (int, int) { return n - 1 - b, n - 1 - a },
		8: func(a, b int) (int, int) { return b, n - 1 - a },
	}[o]
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	for b := range n {
		for a := range n {
			img.SetRGBA(a, b, uprightColor(from(a, b)))
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 100}); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	// APP1 segment: Exif header, big-endian TIFF, one entry: orientation o.
	app1 := []byte("Exif\x00\x00MM\x00*\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x00\x00\x00\x00\x00")
	app1[len(app1)-5] = byte(o)
	out := []byte{0xFF, 0xD8, 0xFF, 0xE1, byte((len(app1) + 2) >> 8), byte(len(app1) + 2)}
	return append(append(out, app1...), data[2:]...)
}

func nearColor(got, want color.RGBA) bool {
	d := func(a, b uint8) int {
		if a > b {
			return int(a - b)
		}
		return int(b - a)
	}
	return d(got.R, want.R) < 60 && d(got.G, want.G) < 60 && d(got.B, want.B) < 60
}

// TestOrientationOnTiles runs the whole program for each EXIF orientation and
// checks that the corners of the upright photo are on the tile where they
// belong.
func TestOrientationOnTiles(t *testing.T) {
	for _, mode := range []string{ModeSingle, ModeFlow} {
		for o := 1; o <= 8; o++ {
			t.Run(fmt.Sprintf("%s/orientation %d", mode, o), func(t *testing.T) {
				cfg := testConfig(t)
				cfg.Mode = mode
				cfg.WhitespaceH, cfg.WhitespaceV = 0, 0
				cfg.Quality = 100
				if err := os.WriteFile(filepath.Join(cfg.Input, "a.jpg"), storedPhoto(t, o), 0o644); err != nil {
					t.Fatal(err)
				}
				if err := run(cfg); err != nil {
					t.Fatal(err)
				}
				tiles := readDir(t, cfg.Output)
				if len(tiles) != 1 {
					t.Fatalf("tiles = %d, want 1", len(tiles))
				}
				f, err := os.Open(filepath.Join(cfg.Output, "export_0000.jpg"))
				if err != nil {
					t.Fatal(err)
				}
				defer f.Close()
				img, err := jpeg.Decode(f)
				if err != nil {
					t.Fatal(err)
				}
				if img.Bounds() != image.Rect(0, 0, 100, 100) {
					t.Fatalf("bounds = %v, want 100x100", img.Bounds())
				}
				for i, p := range []image.Point{{10, 10}, {90, 10}, {10, 90}, {90, 90}} {
					got := color.RGBAModel.Convert(img.At(p.X, p.Y)).(color.RGBA)
					if !nearColor(got, cornerColors[i]) {
						t.Errorf("corner %d at %v = %v, want %v", i, p, got, cornerColors[i])
					}
				}
			})
		}
	}
}
