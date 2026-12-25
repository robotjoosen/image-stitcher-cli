package resizer

import (
	"image"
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

	newWidth := (origWidth * targetHeight) / origHeight

	if newWidth == 0 {
		newWidth = 1
	}

	newImg := image.NewRGBA(image.Rect(0, 0, newWidth, targetHeight))

	xRatio := float64(origWidth) / float64(newWidth)
	yRatio := float64(origHeight) / float64(targetHeight)

	for y := 0; y < targetHeight; y++ {
		for x := 0; x < newWidth; x++ {
			srcX := int(float64(x) * xRatio)
			srcY := int(float64(y) * yRatio)
			newImg.Set(x, y, img.At(bounds.Min.X+srcX, bounds.Min.Y+srcY))
		}
	}

	return newImg
}
