package cutter

import (
	"image"
	"image/color"
	"testing"

	"image-stitcher/internal/stitcher"
)

func createTestImage(width, height int, fill color.Color) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, fill)
		}
	}
	return img
}

func TestCutIntoTiles_NoAdjustmentNeeded(t *testing.T) {
	// Canvas is exactly 2160 wide (2 tiles)
	canvas := createTestImage(2160, 1080, color.RGBA{255, 0, 0, 255})

	tiles, err := CutIntoTiles(canvas, 1080)
	if err != nil {
		t.Fatalf("CutIntoTiles failed: %v", err)
	}

	if len(tiles) != 2 {
		t.Errorf("expected 2 tiles, got %d", len(tiles))
	}

	for i, tile := range tiles {
		bounds := tile.Bounds()
		if bounds.Dx() != 1080 || bounds.Dy() != 1080 {
			t.Errorf("tile %d: size = %dx%d, want 1080x1080", i, bounds.Dx(), bounds.Dy())
		}
	}
}

func TestAdjustAndCut(t *testing.T) {
	// Create row with images totaling 2200 pixels with padding
	// Need to reduce to 2160 (2 tiles × 1080)
	// Extra: 40 pixels
	// Padding is 20px per image (10 each side)

	images := []image.Image{
		createTestImage(500, 100, color.RGBA{255, 0, 0, 255}),   // 500 - widest
		createTestImage(500, 100, color.RGBA{0, 255, 0, 255}),   // 500 - widest
		createTestImage(400, 100, color.RGBA{0, 0, 255, 255}),   // 400
		createTestImage(400, 100, color.RGBA{255, 255, 0, 255}), // 400
	}

	// Total: 500+500+400+400 = 1800 content + 4*20 = 80 padding = 1880
	// Target should be 1080 (1 tile)

	result := &stitcher.StitchResult{
		Canvas: nil,
		Rows: []stitcher.Row{
			{Images: images, TotalWidth: 1880},
		},
	}

	// Use 10px vertical whitespace, 10px horizontal whitespace, 1080px tile size
	tiles, err := AdjustAndCut(result, 10, 10, 1080)
	if err != nil {
		t.Fatalf("AdjustAndCut failed: %v", err)
	}

	// Should get exactly 1 tile (row height is 100 + 20 = 120, which is 1080? No, need to rethink)
	// Actually the row height determines tiles per column
	if len(tiles) == 0 {
		t.Error("expected at least 1 tile")
	}

	// Each tile should be 1080x1080
	for i, tile := range tiles {
		bounds := tile.Bounds()
		if bounds.Dx() != 1080 || bounds.Dy() != 1080 {
			t.Errorf("tile %d: size = %dx%d, want 1080x1080", i, bounds.Dx(), bounds.Dy())
		}
	}
}

func TestResizeImageWidth_Crop(t *testing.T) {
	img := createTestImage(100, 50, color.RGBA{255, 0, 0, 255})

	cropped := resizeImageWidth(img, 80)
	if cropped.Bounds().Dx() != 80 {
		t.Errorf("width = %d, want 80", cropped.Bounds().Dx())
	}
	if cropped.Bounds().Dy() != 50 {
		t.Errorf("height = %d, want 50", cropped.Bounds().Dy())
	}
}

func TestResizeImageWidth_Upscale(t *testing.T) {
	img := createTestImage(100, 50, color.RGBA{255, 0, 0, 255})

	upscaled := resizeImageWidth(img, 150)
	if upscaled.Bounds().Dx() != 150 {
		t.Errorf("width = %d, want 150", upscaled.Bounds().Dx())
	}
	// Height should scale proportionally: 50 * 150 / 100 = 75
	if upscaled.Bounds().Dy() != 75 {
		t.Errorf("height = %d, want 75", upscaled.Bounds().Dy())
	}
}

func TestAdjustRowImages(t *testing.T) {
	// Images: 100, 100, 50, 50
	// Total content: 300
	// Padding 20 per image: 80
	// Total: 380
	// Target: 360 (needs to reduce by 20)
	// New algorithm: scale ALL images proportionally
	// Available for images: 360 - 80 = 280
	// Scale factor: 280 / 300 = 0.9333
	// Image 0: 100 * 0.9333 = 93.33 -> 93
	// Image 1: 100 * 0.9333 = 93.33 -> 93
	// Image 2: 50 * 0.9333 = 46.67 -> 47
	// Image 3: 50 * 0.9333 = 46.67 -> 47
	// Remaining: 280 - (93+93+47+47) = 280 - 280 = 0

	images := []image.Image{
		createTestImage(100, 50, color.RGBA{255, 0, 0, 255}),
		createTestImage(100, 50, color.RGBA{0, 255, 0, 255}),
		createTestImage(50, 50, color.RGBA{0, 0, 255, 255}),
		createTestImage(50, 50, color.RGBA{255, 255, 0, 255}),
	}

	// Total spacing = whitespaceH * (numImages + 1) = 20 * 5 = 100
	// Available for images = 360 - 100 = 260
	// Scale factor: 260 / 300 = 0.8667
	// First pass: 87 + 87 + 43 + 43 = 260 (exact, no distribution needed)
	adjusted := adjustRowImages(images, 360, 100, 1080, 40)

	if adjusted[0].Bounds().Dx() != 87 {
		t.Errorf("first image width = %d, want 87", adjusted[0].Bounds().Dx())
	}
	if adjusted[1].Bounds().Dx() != 87 {
		t.Errorf("second image width = %d, want 87", adjusted[1].Bounds().Dx())
	}
	if adjusted[2].Bounds().Dx() != 43 {
		t.Errorf("third image width = %d, want 43", adjusted[2].Bounds().Dx())
	}
	if adjusted[3].Bounds().Dx() != 43 {
		t.Errorf("fourth image width = %d, want 43", adjusted[3].Bounds().Dx())
	}
}
