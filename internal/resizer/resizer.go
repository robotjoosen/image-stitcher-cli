package resizer

import (
	"image"

	"image-stitcher/internal/layout"

	"golang.org/x/image/draw"
)

func ResizeToHeight(img image.Image, targetHeight int) image.Image {
	if targetHeight <= 0 {
		return image.NewRGBA(image.Rect(0, 0, 0, 0))
	}

	bounds := img.Bounds()
	origWidth := bounds.Dx()
	origHeight := bounds.Dy()

	if origHeight == 0 {
		return image.NewRGBA(image.Rect(0, 0, 0, targetHeight))
	}

	return Scale(img, layout.ScaledWidth(origWidth, origHeight, targetHeight), targetHeight)
}

func Scale(img image.Image, width, height int) image.Image {
	scaled := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.CatmullRom.Scale(scaled, scaled.Bounds(), img, img.Bounds(), draw.Src, nil)
	return scaled
}
