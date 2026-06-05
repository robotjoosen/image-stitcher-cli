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
	// Each image becomes: 100 + 20 = 120px wide (horizontal padding)
	// Two images = 240px, fits in 250px row
	// Height is just the image height (100) since vertical padding is handled by cutter
	result, rows, err := StitchImages(images, 10, 250, 100)
	if err != nil {
		t.Fatalf("StitchImages failed: %v", err)
	}

	bounds := result.Bounds()
	// Width: 100 + 10 + 10 + 100 + 10 + 10 = 240
	// Height: 100 (just image height, vertical padding handled separately)
	if bounds.Dx() != 240 {
		t.Errorf("width = %d, want 240", bounds.Dx())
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
	// Row 1: images 1+2 = 240px (fits)
	// Row 2: image 3 = 120px
	// Height is just image height (100) per row, vertical padding handled by cutter
	result, rows, err := StitchImages(images, 10, 250, 100)
	if err != nil {
		t.Fatalf("StitchImages failed: %v", err)
	}

	bounds := result.Bounds()
	// Width: 240 (max row)
	// Height: 100 + 100 = 200 (two rows, no vertical padding in stitcher)
	if bounds.Dx() != 240 {
		t.Errorf("width = %d, want 240", bounds.Dx())
	}
	if bounds.Dy() != 200 {
		t.Errorf("height = %d, want 200", bounds.Dy())
	}
	if len(rows) != 2 {
		t.Errorf("rows = %d, want 2", len(rows))
	}
}
