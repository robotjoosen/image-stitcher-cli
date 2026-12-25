package cutter

import (
	"image"
	"image/draw"

	"image-stitcher/internal/stitcher"
)

func CutIntoTiles(canvas image.Image, tileSize int) ([]image.Image, error) {
	bounds := canvas.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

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

func AdjustAndCut(result *stitcher.StitchResult, whitespaceH, whitespaceV, tileSize int) ([]image.Image, error) {
	if len(result.Rows) == 0 {
		return []image.Image{}, nil
	}

	vPadding := whitespaceV * 2
	var allTiles []image.Image

	for _, row := range result.Rows {
		targetWidth := ((row.TotalWidth + tileSize - 1) / tileSize) * tileSize
		if targetWidth == 0 {
			targetWidth = tileSize
		}

		numImages := len(row.Images)
		totalHSpacing := whitespaceH * (numImages + 1)
		adjustedImages := adjustRowImages(row.Images, targetWidth, totalHSpacing, tileSize, vPadding)

		rowCanvas := image.NewRGBA(image.Rect(0, 0, targetWidth, tileSize))
		for y := 0; y < tileSize; y++ {
			for x := 0; x < targetWidth; x++ {
				rowCanvas.Set(x, y, image.White)
			}
		}

		xPos := whitespaceH

		for _, img := range adjustedImages {
			bounds := img.Bounds()
			imgHeight := bounds.Dy()
			yPos := whitespaceV + (tileSize-vPadding-imgHeight)/2
			if yPos < whitespaceV {
				yPos = whitespaceV
			}

			draw.Draw(rowCanvas, image.Rect(xPos, yPos, xPos+bounds.Dx(), yPos+bounds.Dy()),
				img, bounds.Min, draw.Over)

			xPos += bounds.Dx() + whitespaceH
		}

		rowTiles, err := CutIntoTiles(rowCanvas, tileSize)
		if err != nil {
			return nil, err
		}
		allTiles = append(allTiles, rowTiles...)
	}

	return allTiles, nil
}

func adjustRowImages(images []image.Image, targetWidth, totalHSpacing, tileSize, vPadding int) []image.Image {
	if len(images) == 0 {
		return images
	}

	contentWidth := 0
	for _, img := range images {
		contentWidth += img.Bounds().Dx()
	}

	availableForImages := targetWidth - totalHSpacing

	scaleFactor := float64(availableForImages) / float64(contentWidth)

	result := make([]image.Image, len(images))
	totalNewWidth := 0
	newWidths := make([]int, len(images))

	for i, img := range images {
		origWidth := img.Bounds().Dx()
		newWidth := int(float64(origWidth) * scaleFactor)
		if newWidth < 1 {
			newWidth = 1
		}
		newWidths[i] = newWidth
		totalNewWidth += newWidth
	}

	remaining := availableForImages - totalNewWidth
	for remaining > 0 {
		for i := 0; i < len(newWidths) && remaining > 0; i++ {
			newWidths[i]++
			remaining--
		}
	}

	for i, img := range images {
		resized := resizeImageWidth(img, newWidths[i])
		result[i] = cropImageHeight(resized, tileSize-vPadding)
	}

	return result
}

func resizeImageWidth(img image.Image, newWidth int) image.Image {
	bounds := img.Bounds()
	height := bounds.Dy()
	oldWidth := bounds.Dx()

	if newWidth == oldWidth {
		return img
	}

	if newWidth < oldWidth {
		startX := (oldWidth - newWidth) / 2
		cropped := image.NewRGBA(image.Rect(0, 0, newWidth, height))
		draw.Draw(cropped, cropped.Bounds(), img, image.Point{bounds.Min.X + startX, bounds.Min.Y}, draw.Src)
		return cropped
	}

	newHeight := height * newWidth / oldWidth
	scaled := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))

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

func cropImageHeight(img image.Image, maxHeight int) image.Image {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	if height <= maxHeight {
		return img
	}

	startY := (height - maxHeight) / 2
	cropped := image.NewRGBA(image.Rect(0, 0, width, maxHeight))
	draw.Draw(cropped, cropped.Bounds(), img, image.Point{bounds.Min.X, bounds.Min.Y + startY}, draw.Src)
	return cropped
}
