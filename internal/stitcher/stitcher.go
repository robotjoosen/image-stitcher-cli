package stitcher

import (
	"image"
	"image/color"
	"image/draw"
)

// Row represents a row of images with calculated dimensions
type Row struct {
	Images     []image.Image
	TotalWidth int // Width including horizontal padding
}

// StitchResult contains the stitched canvas and row information
type StitchResult struct {
	Canvas image.Image
	Rows   []Row
}

// StitchImages arranges images in rows with whitespace padding
// whitespaceH: horizontal padding (left/right), whitespaceV: vertical padding (top/bottom)
// Returns canvas and row metadata for width adjustment
func StitchImages(images []image.Image, whitespaceH, maxWidth, imageHeight int) (image.Image, []Row, error) {
	if len(images) == 0 {
		return image.NewRGBA(image.Rect(0, 0, 0, 0)), []Row{}, nil
	}

	// Calculate dimensions
	hPadding := whitespaceH * 2 // Horizontal padding (left + right)
	imageHeightWithPadding := imageHeight // Images are already sized for vertical fit

	// Group images into rows
	var rows []Row
	var currentRowImages []image.Image
	var currentRowWidth int

	for _, img := range images {
		imgWidth := img.Bounds().Dx()
		itemWidth := imgWidth + hPadding

		// Start new row if this image wouldn't fit
		if len(currentRowImages) > 0 && currentRowWidth+itemWidth > maxWidth {
			rows = append(rows, Row{
				Images:     currentRowImages,
				TotalWidth: currentRowWidth,
			})
			currentRowImages = []image.Image{img}
			currentRowWidth = itemWidth
		} else {
			currentRowImages = append(currentRowImages, img)
			currentRowWidth += itemWidth
		}
	}

	// Add last row
	if len(currentRowImages) > 0 {
		rows = append(rows, Row{
			Images:     currentRowImages,
			TotalWidth: currentRowWidth,
		})
	}

	// Calculate final dimensions
	canvasWidth := 0
	for _, row := range rows {
		if row.TotalWidth > canvasWidth {
			canvasWidth = row.TotalWidth
		}
	}
	canvasHeight := len(rows) * imageHeightWithPadding

	// Create canvas with white background
	canvas := image.NewRGBA(image.Rect(0, 0, canvasWidth, canvasHeight))
	draw.Draw(canvas, canvas.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)

	// Draw images onto canvas
	// Images are already vertically centered by their height
	yOffset := 0
	for _, row := range rows {
		xOffset := whitespaceH
		for _, img := range row.Images {
			bounds := img.Bounds()
			// Images are pre-sized to fit vertically within tileSize - 2*whitespaceV
			// Just draw them at yOffset with horizontal offset
			draw.Draw(canvas, image.Rect(xOffset, yOffset, xOffset+bounds.Dx(), yOffset+bounds.Dy()),
				img, bounds.Min, draw.Over)
			xOffset += bounds.Dx() + hPadding
		}
		yOffset += imageHeightWithPadding
	}

	return canvas, rows, nil
}
