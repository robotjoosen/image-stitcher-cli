package resizer

import (
	"image"
	"image/color"
	"testing"
)

func createTestImage(width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), 0, 255})
		}
	}
	return img
}

func TestResizeToHeight(t *testing.T) {
	tests := []struct {
		name           string
		origWidth      int
		origHeight     int
		targetHeight   int
		expectedWidth  int
		expectedHeight int
	}{
		{"square", 100, 100, 50, 50, 50},
		{"wide", 200, 100, 50, 100, 50},
		{"tall", 100, 200, 50, 25, 50},
		{"zero height", 100, 100, 0, 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img := createTestImage(tt.origWidth, tt.origHeight)
			result := ResizeToHeight(img, tt.targetHeight)

			if result.Bounds().Dy() != tt.expectedHeight {
				t.Errorf("height = %d, want %d", result.Bounds().Dy(), tt.expectedHeight)
			}
			if result.Bounds().Dx() != tt.expectedWidth {
				t.Errorf("width = %d, want %d", result.Bounds().Dx(), tt.expectedWidth)
			}
		})
	}
}

func TestScaleAveragesDetail(t *testing.T) {
	stripes := image.NewGray(image.Rect(0, 0, 400, 400))
	for y := range 400 {
		for x := range 400 {
			stripes.SetGray(x, y, color.Gray{Y: uint8(x % 2 * 255)})
		}
	}

	scaled := Scale(stripes, 100, 100)

	got := color.GrayModel.Convert(scaled.At(50, 50)).(color.Gray).Y
	if got < 118 || got > 138 {
		t.Errorf("fine black and white stripes became %d, want about 128", got)
	}
}
