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

const uprightW, uprightH = 60, 40

// uprightColor gives the colour of the upright photo at (x, y): one colour for
// each quarter.
func uprightColor(x, y int) color.RGBA {
	i := 0
	if x >= uprightW/2 {
		i++
	}
	if y >= uprightH/2 {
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
	w, h := uprightW, uprightH
	// from maps a pixel of the stored photo to the upright pixel it shows.
	from := map[int]func(a, b int) (int, int){
		1: func(a, b int) (int, int) { return a, b },
		2: func(a, b int) (int, int) { return w - 1 - a, b },
		3: func(a, b int) (int, int) { return w - 1 - a, h - 1 - b },
		4: func(a, b int) (int, int) { return a, h - 1 - b },
		5: func(a, b int) (int, int) { return b, a },
		6: func(a, b int) (int, int) { return w - 1 - b, a },
		7: func(a, b int) (int, int) { return w - 1 - b, h - 1 - a },
		8: func(a, b int) (int, int) { return b, h - 1 - a },
	}[o]
	sw, sh := w, h // size of the stored photo
	if o >= 5 {
		sw, sh = h, w
	}
	img := image.NewRGBA(image.Rect(0, 0, sw, sh))
	for b := range sh {
		for a := range sw {
			img.SetRGBA(a, b, uprightColor(from(a, b)))
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 100}); err != nil {
		t.Fatal(err)
	}
	return withOrientation(buf.Bytes(), byte(o))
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

func readTile(t *testing.T, dir string, i int) image.Image {
	t.Helper()
	f, err := os.Open(filepath.Join(dir, fmt.Sprintf("export_%04d.jpg", i)))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := jpeg.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds() != image.Rect(0, 0, 100, 100) {
		t.Fatalf("tile %d bounds = %v, want 100x100", i, img.Bounds())
	}
	return img
}

func isWhite(c color.RGBA) bool { return nearColor(c, color.RGBA{255, 255, 255, 255}) }

// TestOrientationOnTiles runs the whole program for each EXIF orientation with
// a photo of 60x40 (upright) and checks that the corners of the upright photo
// are on the tile where they belong, and that the edges of the photo are
// where its shape puts them. A photo turned by 90 degrees that keeps the old
// width and height would have another shape.
//
// Single mode: the photo is 100x67 in the middle of one tile, with white above
// and below. Flow mode: the photo is scaled to two tiles wide (200x133) and
// cropped above and below, so the shape shows in where the split between the
// colours is: at x=100 (between the tiles) and y=50.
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
				want := 1
				if mode == ModeFlow {
					want = 2
				}
				if len(tiles) != want {
					t.Fatalf("tiles = %d, want %d", len(tiles), want)
				}
				at := func(tile, x, y int, img []image.Image) color.RGBA {
					return color.RGBAModel.Convert(img[tile].At(x, y)).(color.RGBA)
				}
				var imgs []image.Image
				for i := range want {
					imgs = append(imgs, readTile(t, cfg.Output, i))
				}
				type probe struct {
					tile, x, y int
					color      int // index in cornerColors, or -1 for white
				}
				var probes []probe
				if mode == ModeSingle {
					probes = []probe{
						// the four corners of the photo
						{0, 3, 20, 0}, {0, 96, 20, 1}, {0, 3, 80, 2}, {0, 96, 80, 3},
						// the edges of the photo: white outside, photo inside
						{0, 25, 12, -1}, {0, 25, 88, -1}, {0, 25, 22, 0}, {0, 25, 78, 2},
						// the split between the colours, in the middle
						{0, 46, 46, 0}, {0, 54, 46, 1}, {0, 46, 54, 2}, {0, 54, 54, 3},
					}
				} else {
					probes = []probe{
						// the four corners of the photo
						{0, 3, 3, 0}, {1, 96, 3, 1}, {0, 3, 96, 2}, {1, 96, 96, 3},
						// the split between the colours: x=100 is the tile edge, y=50
						{0, 96, 46, 0}, {0, 96, 54, 2}, {1, 4, 46, 1}, {1, 4, 54, 3},
					}
				}
				for _, p := range probes {
					got := at(p.tile, p.x, p.y, imgs)
					if p.color < 0 {
						if !isWhite(got) {
							t.Errorf("tile %d at (%d,%d) = %v, want white", p.tile, p.x, p.y, got)
						}
					} else if !nearColor(got, cornerColors[p.color]) {
						t.Errorf("tile %d at (%d,%d) = %v, want %v", p.tile, p.x, p.y, got, cornerColors[p.color])
					}
				}
			})
		}
	}
}
