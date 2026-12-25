package cutter

import (
	"image"
	"image/draw"

	"image-stitcher/internal/stitcher"
)

// CutIntoTiles cuts a canvas into tiles of the specified size
func CutIntoTiles(canvas image.Image, tileSize int) ([]image.Image, error) {
	bounds := canvas.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Calculate how many tiles per row and how many rows
	tilesPerRow := width / tileSize
	numRows := height / tileSize

	if tilesPerRow == 0 {
		tilesPerRow = 1
	}
	if numRows == 0 {
		numRows = 1
	}

	var tiles []image.Image

	for row := 0; row < numRows; row++ {
		for col := 0; col < tilesPerRow; col++ {
			x := bounds.Min.X + col*tileSize
			y := bounds.Min.Y + row*tileSize

			tile := image.NewRGBA(image.Rect(0, 0, tileSize, tileSize))
			draw.Draw(tile, tile.Bounds(), canvas, image.Point{x, y}, draw.Src)
			tiles = append(tiles, tile)
		}
	}

	return tiles, nil
}

// AdjustAndCut adjusts row widths then cuts into tiles
// Each row is processed independently to avoid extra white space in shorter rows
// whitespaceH: horizontal padding (left/right), whitespaceV: vertical padding (top/bottom)
func AdjustAndCut(result *stitcher.StitchResult, whitespaceH, whitespaceV, tileSize int) ([]image.Image, error) {
	if len(result.Rows) == 0 {
		return []image.Image{}, nil
	}

	vPadding := whitespaceV * 2 // Vertical padding (top + bottom)
	var allTiles []image.Image

	// Process each row independently
	for _, row := range result.Rows {
		// Calculate target width for this row (nearest multiple of tileSize)
		targetWidth := ((row.TotalWidth + tileSize - 1) / tileSize) * tileSize
		if targetWidth == 0 {
			targetWidth = tileSize
		}

		// Adjust images in this row to fit the target width
		// Horizontal spacing: whitespaceH at start, between images, and at end
		// Total horizontal spacing = whitespaceH * (numImages + 1)
		numImages := len(row.Images)
		totalHSpacing := whitespaceH * (numImages + 1)
		adjustedImages := adjustRowImages(row.Images, targetWidth, totalHSpacing, tileSize, vPadding)

		// Create a canvas just for this row
		rowCanvas := image.NewRGBA(image.Rect(0, 0, targetWidth, tileSize))
		// Fill with white
		for y := 0; y < tileSize; y++ {
			for x := 0; x < targetWidth; x++ {
				rowCanvas.Set(x, y, image.White)
			}
		}

		// Draw images onto row canvas
		// Position images with whitespaceH at start, between images, and at end
		xPos := whitespaceH

		for _, img := range adjustedImages {
			bounds := img.Bounds()
			// Center image vertically with vertical padding
			imgHeight := bounds.Dy()
			// yPos calculation: whitespaceV + (remaining space - imgHeight) / 2
			yPos := whitespaceV + (tileSize-vPadding-imgHeight)/2
			// Always ensure top padding is respected
			if yPos < whitespaceV {
				yPos = whitespaceV
			}
			// If image is too tall to fit with both paddings, prioritize top padding
			// and let it extend toward bottom (crop if necessary)

			// Draw the image at current position
			draw.Draw(rowCanvas, image.Rect(xPos, yPos, xPos+bounds.Dx(), yPos+bounds.Dy()),
				img, bounds.Min, draw.Over)

			// Move to next position (add image width + whitespaceH gap)
			xPos += bounds.Dx() + whitespaceH
		}

		// Cut this row into tiles and append to result
		rowTiles, err := CutIntoTiles(rowCanvas, tileSize)
		if err != nil {
			return nil, err
		}
		allTiles = append(allTiles, rowTiles...)
	}

	return allTiles, nil
}

// adjustRowImages scales ALL images proportionally to fit targetWidth exactly
// This ensures white space is uniform across all tiles
func adjustRowImages(images []image.Image, targetWidth, padding, tileSize, vPadding int) []image.Image {
	if len(images) == 0 {
		return images
	}

	// Calculate current content width (excluding padding)
	contentWidth := 0
	for _, img := range images {
		contentWidth += img.Bounds().Dx()
	}

	// padding is the total horizontal spacing (start + gaps + end)
	availableForImages := targetWidth - padding

	// Always scale images so they fill the target width exactly
	// This ensures no excess white space at the end
	scaleFactor := float64(availableForImages) / float64(contentWidth)

	result := make([]image.Image, len(images))
	totalNewWidth := 0
	newWidths := make([]int, len(images))

	// First pass: calculate target widths
	for i, img := range images {
		origWidth := img.Bounds().Dx()
		newWidth := int(float64(origWidth) * scaleFactor)
		if newWidth < 1 {
			newWidth = 1
		}
		newWidths[i] = newWidth
		totalNewWidth += newWidth
	}

	// Distribute remaining pixels to reach exact target
	remaining := availableForImages - totalNewWidth
	for remaining > 0 {
		// Add 1 pixel to each image until we've distributed all remaining pixels
		for i := 0; i < len(newWidths) && remaining > 0; i++ {
			newWidths[i]++
			remaining--
		}
	}

	// Second pass: resize images
	for i, img := range images {
		resized := resizeImageWidth(img, newWidths[i])
		// Crop vertically if image is too tall for the tile with padding
		result[i] = cropImageHeight(resized, tileSize-vPadding)
	}

	return result
}

// resizeImageWidth resizes an image to a specific width (centered crop or upscale)
func resizeImageWidth(img image.Image, newWidth int) image.Image {
	bounds := img.Bounds()
	height := bounds.Dy()
	oldWidth := bounds.Dx()

	if newWidth == oldWidth {
		return img
	}

	if newWidth < oldWidth {
		// Crop down - take center portion
		startX := (oldWidth - newWidth) / 2
		cropped := image.NewRGBA(image.Rect(0, 0, newWidth, height))
		draw.Draw(cropped, cropped.Bounds(), img, image.Point{bounds.Min.X + startX, bounds.Min.Y}, draw.Src)
		return cropped
	}

	// Scale up - resize using simple nearest neighbor
	newHeight := height * newWidth / oldWidth
	scaled := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))

	// Simple nearest neighbor scaling
	xRatio := float64(oldWidth) / float64(newWidth)
	yRatio := float64(height) / float64(newHeight)

	for y := 0; y < newHeight; y++ {
		for x := 0; x < newWidth; x++ {
			srcX := int(float64(x) * xRatio)
			srcY := int(float64(y) * yRatio)
			scaled.Set(x, y, img.At(bounds.Min.X+srcX, bounds.Min.Y+srcY))
		}
	}

	return scaled
}

// cropImageHeight crops an image vertically if it exceeds maxHeight
func cropImageHeight(img image.Image, maxHeight int) image.Image {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	if height <= maxHeight {
		return img
	}

	// Crop from center
	startY := (height - maxHeight) / 2
	cropped := image.NewRGBA(image.Rect(0, 0, width, maxHeight))
	draw.Draw(cropped, cropped.Bounds(), img, image.Point{bounds.Min.X, bounds.Min.Y + startY}, draw.Src)
	return cropped
}
