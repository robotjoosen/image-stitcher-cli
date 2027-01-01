package cutter

import (
	"image"
	"image/color"
	"testing"

	"image-stitcher/internal/layout"
)

func TestPlaceAndTiles(t *testing.T) {
	canvas := NewCanvas(2, 100, 60)
	photo := image.NewRGBA(image.Rect(0, 0, 50, 30))
	for y := range 30 {
		for x := range 50 {
			photo.SetRGBA(x, y, color.RGBA{200, 0, 0, 255})
		}
	}
	Place(canvas, photo, layout.Photo{X: 90, Y: 10, Width: 100, Height: 40, CropTop: 10, CropBottom: 10}, 0)

	tiles := Tiles(canvas, 100, 60)
	if len(tiles) != 2 {
		t.Fatalf("tiles = %d, want 2", len(tiles))
	}
	for i, tile := range tiles {
		if tile.Bounds().Dx() != 100 || tile.Bounds().Dy() != 60 {
			t.Errorf("tile %d: size = %v", i, tile.Bounds().Size())
		}
	}
	if r, _, _, _ := canvas.At(150, 30).RGBA(); r>>8 != 200 {
		t.Errorf("photo not drawn: %v", canvas.At(150, 30))
	}
	if r, g, _, _ := canvas.At(150, 5).RGBA(); r != 0xffff || g != 0xffff {
		t.Errorf("white expected above the photo: %v", canvas.At(150, 5))
	}
}

// A photo with a different crop at the top and at the bottom: the red upper
// half and the blue lower half show which part ends up on the canvas.
func TestPlaceCropsTopAndBottomApart(t *testing.T) {
	canvas := NewCanvas(1, 40, 80)
	photo := image.NewRGBA(image.Rect(0, 0, 20, 100))
	for y := range 100 {
		c := color.RGBA{200, 0, 0, 255}
		if y >= 50 {
			c = color.RGBA{0, 0, 200, 255}
		}
		for x := range 20 {
			photo.SetRGBA(x, y, c)
		}
	}
	// the photo is 100 high; 40 is cropped at the top and 10 at the bottom,
	// so rows 40..89 of it are drawn at y 10..59: red down to y 19, then blue
	Place(canvas, photo, layout.Photo{X: 10, Y: 10, Width: 20, Height: 50, CropTop: 40, CropBottom: 10}, 0)

	at := func(y int) (uint32, uint32) {
		r, _, b, _ := canvas.At(20, y).RGBA()
		return r >> 8, b >> 8
	}
	for _, y := range []int{10, 12, 17, 19} {
		if r, b := at(y); r < 190 || b > 10 {
			t.Errorf("y %d: want red, got r=%d b=%d", y, r, b)
		}
	}
	for _, y := range []int{20, 22, 40, 57, 59} {
		if r, b := at(y); b < 190 || r > 10 {
			t.Errorf("y %d: want blue, got r=%d b=%d", y, r, b)
		}
	}
	for _, y := range []int{5, 9} {
		if r, b := at(y); r < 250 || b < 250 {
			t.Errorf("y %d: want white above the photo, got r=%d b=%d", y, r, b)
		}
	}
	for _, y := range []int{60, 65} {
		if r, b := at(y); r < 250 || b < 250 {
			t.Errorf("y %d: want white below the photo, got r=%d b=%d", y, r, b)
		}
	}
}
