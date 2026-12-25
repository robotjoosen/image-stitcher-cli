package stitcher

import (
	"image"
	"image/color"
	"image/draw"
)

type Row struct {
	Images     []image.Image
	TotalWidth int
}

type StitchResult struct {
	Canvas image.Image
	Rows   []Row
}

func StitchImages(images []image.Image, whitespaceH, maxWidth, imageHeight int) (image.Image, []Row, error) {
	if len(images) == 0 {
		return image.NewRGBA(image.Rect(0, 0, 0, 0)), []Row{}, nil
	}

	var rows []Row
	var currentRowImages []image.Image
	var currentRowWidth int

	for _, img := range images {
		imgWidth := img.Bounds().Dx()

		if len(currentRowImages) > 0 && currentRowWidth+whitespaceH+imgWidth > maxWidth {
			rows = append(rows, Row{
				Images:     currentRowImages,
				TotalWidth: currentRowWidth + whitespaceH,
			})
			currentRowImages = []image.Image{img}
			currentRowWidth = whitespaceH + imgWidth
		} else {
			currentRowImages = append(currentRowImages, img)
			if len(currentRowImages) == 1 {
				currentRowWidth = whitespaceH + imgWidth
			} else {
				currentRowWidth += whitespaceH + imgWidth
			}
		}
	}

	if len(currentRowImages) > 0 {
		rows = append(rows, Row{
			Images:     currentRowImages,
			TotalWidth: currentRowWidth + whitespaceH,
		})
	}

	canvasWidth := 0
	for _, row := range rows {
		if row.TotalWidth > canvasWidth {
			canvasWidth = row.TotalWidth
		}
	}
	canvasHeight := len(rows) * imageHeight

	canvas := image.NewRGBA(image.Rect(0, 0, canvasWidth, canvasHeight))
	draw.Draw(canvas, canvas.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)

	yOffset := 0
	for _, row := range rows {
		xOffset := whitespaceH
		for _, img := range row.Images {
			bounds := img.Bounds()
			draw.Draw(canvas, image.Rect(xOffset, yOffset, xOffset+bounds.Dx(), yOffset+bounds.Dy()),
				img, bounds.Min, draw.Over)
			xOffset += bounds.Dx() + whitespaceH
		}
		yOffset += imageHeight
	}

	return canvas, rows, nil
}
