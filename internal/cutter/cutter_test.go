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
	images := []image.Image{
		createTestImage(500, 100, color.RGBA{255, 0, 0, 255}),
		createTestImage(500, 100, color.RGBA{0, 255, 0, 255}),
		createTestImage(400, 100, color.RGBA{0, 0, 255, 255}),
		createTestImage(400, 100, color.RGBA{255, 255, 0, 255}),
	}

	result := &stitcher.StitchResult{
		Canvas: nil,
		Rows: []stitcher.Row{
			{Images: images, TotalWidth: 1880},
		},
	}

	tiles, err := AdjustAndCut(result, 10, 10, 1080)
	if err != nil {
		t.Fatalf("AdjustAndCut failed: %v", err)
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
	if upscaled.Bounds().Dy() != 75 {
		t.Errorf("height = %d, want 75", upscaled.Bounds().Dy())
	}
}

func TestAdjustRowImages(t *testing.T) {
	images := []image.Image{
		createTestImage(100, 50, color.RGBA{255, 0, 0, 255}),
		createTestImage(100, 50, color.RGBA{0, 255, 0, 255}),
		createTestImage(50, 50, color.RGBA{0, 0, 255, 255}),
		createTestImage(50, 50, color.RGBA{255, 255, 0, 255}),
	}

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
