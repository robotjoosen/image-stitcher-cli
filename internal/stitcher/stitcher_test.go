package stitcher

import (
	"image"
	"image/color"
	"testing"
)

func createTestImage(width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{uint8(x % 256), uint8(y % 256), 0, 255})
		}
	}
	return img
}

func TestStitchImages(t *testing.T) {
	img1 := createTestImage(100, 100)
	img2 := createTestImage(100, 100)
	images := []image.Image{img1, img2}

	result, rows, err := StitchImages(images, 10, 250, 100)
	if err != nil {
		t.Fatalf("StitchImages failed: %v", err)
	}

	bounds := result.Bounds()
	if bounds.Dx() != 230 {
		t.Errorf("width = %d, want 230", bounds.Dx())
	}
	if bounds.Dy() != 100 {
		t.Errorf("height = %d, want 100", bounds.Dy())
	}
	if len(rows) != 1 {
		t.Errorf("rows = %d, want 1", len(rows))
	}
}

func TestStitchImagesMultiRow(t *testing.T) {
	images := []image.Image{
		createTestImage(100, 100),
		createTestImage(100, 100),
		createTestImage(100, 100),
	}

	result, rows, err := StitchImages(images, 10, 250, 100)
	if err != nil {
		t.Fatalf("StitchImages failed: %v", err)
	}

	bounds := result.Bounds()
	if bounds.Dx() != 230 {
		t.Errorf("width = %d, want 230", bounds.Dx())
	}
	if bounds.Dy() != 200 {
		t.Errorf("height = %d, want 200", bounds.Dy())
	}
	if len(rows) != 2 {
		t.Errorf("rows = %d, want 2", len(rows))
	}
}
