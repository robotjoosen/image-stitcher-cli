package cutter

import (
	"image"
	"image/draw"

	"image-stitcher/internal/stitcher"
)

func CutRows(rows []stitcher.Row, whitespaceH, whitespaceV, tileSize int) []image.Image {
	var tiles []image.Image
	for _, row := range rows {
		tilesInRow := (row.TotalWidth + tileSize - 1) / tileSize
		canvas := image.NewRGBA(image.Rect(0, 0, tilesInRow*tileSize, tileSize))
		draw.Draw(canvas, canvas.Bounds(), image.White, image.Point{}, draw.Src)

		x := whitespaceH
		for _, img := range widenToFill(row, canvas.Bounds().Dx()) {
			bounds := img.Bounds()
			slot := image.Rect(x, whitespaceV, x+bounds.Dx(), tileSize-whitespaceV)
			cropTop := (bounds.Dy() - slot.Dy()) / 2
			draw.Draw(canvas, slot, img, bounds.Min.Add(image.Pt(0, cropTop)), draw.Over)
			x += bounds.Dx() + whitespaceH
		}

		for i := range tilesInRow {
			tile := image.Rect(i*tileSize, 0, (i+1)*tileSize, tileSize)
			tiles = append(tiles, canvas.SubImage(tile))
		}
	}
	return tiles
}

func widenToFill(row stitcher.Row, targetWidth int) []image.Image {
	contentWidth := 0
	for _, img := range row.Images {
		contentWidth += img.Bounds().Dx()
	}
	available := contentWidth + targetWidth - row.TotalWidth

	widths := make([]int, len(row.Images))
	remaining := available
	for i, img := range row.Images {
		widths[i] = img.Bounds().Dx() * available / contentWidth
		remaining -= widths[i]
	}
	for i := range remaining {
		widths[i]++
	}

	widened := make([]image.Image, len(row.Images))
	for i, img := range row.Images {
		widened[i] = scaleToWidth(img, widths[i])
	}
	return widened
}

func scaleToWidth(img image.Image, newWidth int) image.Image {
	bounds := img.Bounds()
	height := bounds.Dy()
	oldWidth := bounds.Dx()

	if newWidth == oldWidth {
		return img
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
