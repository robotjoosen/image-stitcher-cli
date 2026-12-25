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
