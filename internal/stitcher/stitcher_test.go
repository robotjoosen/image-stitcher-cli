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

	// Stitch with 10px horizontal whitespace, max width 250px
	// Uniform spacing: 10px at start, between images, and at end
	// Row: 10 + 100 + 10 + 100 + 10 = 230px
	// Height is just the image height (100) since vertical padding is handled by cutter
	result, rows, err := StitchImages(images, 10, 250, 100)
	if err != nil {
		t.Fatalf("StitchImages failed: %v", err)
	}

	bounds := result.Bounds()
	// Width: 10 + 100 + 10 + 100 + 10 = 230 (uniform spacing at start, between, and end)
	// Height: 100 (just image height, vertical padding handled separately)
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
	// Create test images
	images := []image.Image{
		createTestImage(100, 100),
		createTestImage(100, 100),
		createTestImage(100, 100),
	}

	// Stitch with 10px horizontal whitespace, max width 250px
	// Row 1: 10 + 100 + 10 + 100 + 10 = 230px (fits)
	// Row 2: 10 + 100 + 10 = 120px
	// Height is just image height (100) per row, vertical padding handled by cutter
	result, rows, err := StitchImages(images, 10, 250, 100)
	if err != nil {
		t.Fatalf("StitchImages failed: %v", err)
	}

	bounds := result.Bounds()
	// Width: 230 (max row)
	// Height: 100 + 100 = 200 (two rows, no vertical padding in stitcher)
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
