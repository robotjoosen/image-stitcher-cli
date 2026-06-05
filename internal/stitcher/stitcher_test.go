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
	// Create test images: two 100x100 images
	img1 := createTestImage(100, 100)
	img2 := createTestImage(100, 100)
	images := []image.Image{img1, img2}

	// Stitch with 10px whitespace, max width 250px
	// Each image becomes: 100 + 20 = 120px wide
	// Two images = 240px, fits in 250px row
	result, rows, err := StitchImages(images, 10, 250, 100)
	if err != nil {
		t.Fatalf("StitchImages failed: %v", err)
	}

	bounds := result.Bounds()
	// Width: 100 + 10 + 10 + 100 + 10 + 10 = 240
	// Height: 100 + 10 + 10 = 120
	if bounds.Dx() != 240 {
		t.Errorf("width = %d, want 240", bounds.Dx())
	}
	if bounds.Dy() != 120 {
		t.Errorf("height = %d, want 120", bounds.Dy())
	}
	if len(rows) != 1 {
		t.Errorf("rows = %d, want 1", len(rows))
	}
}

func TestStitchImagesMultiRow(t *testing.T) {
	// Create test images
	images := []image.Image{
		createTestImage(100, 100),
		createTestImage(100, 100),
		createTestImage(100, 100),
	}

	// Stitch with 10px whitespace, max width 250px
	// Row 1: images 1+2 = 240px (fits)
	// Row 2: image 3 = 120px
	result, rows, err := StitchImages(images, 10, 250, 100)
	if err != nil {
		t.Fatalf("StitchImages failed: %v", err)
	}

	bounds := result.Bounds()
	// Width: 240 (max row)
	// Height: 120 + 120 = 240 (two rows)
	if bounds.Dx() != 240 {
		t.Errorf("width = %d, want 240", bounds.Dx())
	}
	if bounds.Dy() != 240 {
		t.Errorf("height = %d, want 240", bounds.Dy())
	}
	if len(rows) != 2 {
		t.Errorf("rows = %d, want 2", len(rows))
	}
}
