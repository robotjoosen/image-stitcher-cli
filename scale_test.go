package main

import (
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/image/draw"
)

func readJPEG(t *testing.T, path string) image.Image {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := jpeg.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// detail is the mean absolute difference between neighbouring pixels.
func detail(img image.Image, r image.Rectangle) float64 {
	var sum, n float64
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X-1; x++ {
			a, _, _, _ := img.At(x, y).RGBA()
			b, _, _, _ := img.At(x+1, y).RGBA()
			d := float64(a) - float64(b)
			if d < 0 {
				d = -d
			}
			sum += d
			n++
		}
	}
	return sum / n
}

func TestFlowScalesOnce(t *testing.T) {
	cfg := testConfig(t)
	cfg.TargetSize, cfg.WhitespaceH, cfg.WhitespaceV, cfg.MaxWidth, cfg.Quality = 1080, 20, 20, 0, 100
	// A photo of 2400x3600 in fine stripes; the row is short, so flow
	// enlarges it by half to fill the tile.
	src := image.NewGray(image.Rect(0, 0, 2400, 3600))
	for y := range 3600 {
		for x := range 2400 {
			if (x/2+y/2)%2 == 0 {
				src.SetGray(x, y, color.Gray{255})
			}
		}
	}
	f, err := os.Create(filepath.Join(cfg.Input, "a.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(f, src, &jpeg.Options{Quality: 100}); err != nil {
		t.Fatal(err)
	}
	f.Close()

	if err := run(cfg); err != nil {
		t.Fatal(err)
	}
	got := readJPEG(t, filepath.Join(cfg.Output, "export_0000.jpg"))

	plan := planFor(t, cfg, "2400x3600")
	p := plan.Photos[0]
	if p.Width != 1040 || plan.Tiles != 1 {
		t.Fatalf("unexpected plan: %+v", plan)
	}
	// one scale from the original to the final size
	want := image.NewRGBA(image.Rect(0, 0, p.Width, p.Height+p.CropTop+p.CropBottom))
	draw.CatmullRom.Scale(want, want.Bounds(), src, src.Bounds(), draw.Src, nil)

	area := image.Rect(p.X+10, p.Y+10, p.X+p.Width-10, p.Y+p.Height-10)
	wantArea := area.Sub(image.Pt(p.X, p.Y-p.CropTop))
	have, ref := detail(got, area), detail(want, wantArea)
	if have < 0.9*ref {
		t.Errorf("detail = %.0f, one scale from the original keeps %.0f", have, ref)
	}
}

func TestFlowLayout(t *testing.T) {
	cfg := testConfig(t)
	writeInputs(t, cfg.Input)
	cfg.Quality = 100
	if err := run(cfg); err != nil {
		t.Fatal(err)
	}
	// Computed by hand: slot 92, widths 138/61/138. The wide photos fill two
	// tiles each and the tall one fills one: 194/96/194 at x 4, 202 and 302.
	files := readDir(t, cfg.Output)
	if len(files) != 5 {
		t.Fatalf("tiles = %d, want 5", len(files))
	}
	strip := image.NewRGBA(image.Rect(0, 0, 500, 100))
	for i := range 5 {
		img := readJPEG(t, filepath.Join(cfg.Output, "export_000"+string(rune('0'+i))+".jpg"))
		draw.Draw(strip, image.Rect(i*100, 0, i*100+100, 100), img, image.Point{}, draw.Src)
	}
	cases := []struct {
		x, y int
		want color.RGBA
	}{
		{20, 50, color.RGBA{200, 0, 0, 255}}, {150, 6, color.RGBA{200, 0, 0, 255}}, {150, 93, color.RGBA{200, 0, 0, 255}},
		{250, 50, color.RGBA{0, 200, 0, 255}}, {290, 6, color.RGBA{0, 200, 0, 255}},
		{320, 50, color.RGBA{0, 0, 200, 255}}, {490, 93, color.RGBA{0, 0, 200, 255}},
		{1, 50, white}, {200, 50, white}, {300, 50, white}, {498, 50, white},
		{100, 1, white}, {100, 98, white}, {300, 2, white}, {300, 97, white},
	}
	for _, c := range cases {
		if got := strip.At(c.x, c.y); !near(got, c.want) {
			t.Errorf("pixel %d,%d = %v, want %v", c.x, c.y, got, c.want)
		}
	}
}

var white = color.RGBA{255, 255, 255, 255}
