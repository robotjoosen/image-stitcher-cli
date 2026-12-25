package cutter

import (
	"image"
	"image/draw"

	"image-stitcher/internal/resizer"
	"image-stitcher/internal/stitcher"
)

const maxWidenPercent = 10

func CutRows(rows []stitcher.Row, whitespaceH, whitespaceV, tileSize int) []image.Image {
	var tiles []image.Image
	for _, row := range rows {
		tilesInRow := (row.TotalWidth + tileSize - 1) / tileSize
		canvas := image.NewRGBA(image.Rect(0, 0, tilesInRow*tileSize, tileSize))
		draw.Draw(canvas, canvas.Bounds(), image.White, image.Point{}, draw.Src)

		images := row.Images
		x := whitespaceH
		if spare := canvas.Bounds().Dx() - row.TotalWidth; spare*100 <= contentWidth(row)*maxWidenPercent {
			images = widenToFill(row, spare)
		} else {
			x += spare / 2
		}

		for _, img := range images {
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

func SingleTile(img image.Image, whitespaceH, whitespaceV, tileSize int) image.Image {
	bounds := img.Bounds()
	maxWidth, maxHeight := tileSize-2*whitespaceH, tileSize-2*whitespaceV
	width, height := maxWidth, max(1, bounds.Dy()*maxWidth/bounds.Dx())
	if height > maxHeight {
		width, height = max(1, bounds.Dx()*maxHeight/bounds.Dy()), maxHeight
	}

	tile := image.NewRGBA(image.Rect(0, 0, tileSize, tileSize))
	draw.Draw(tile, tile.Bounds(), image.White, image.Point{}, draw.Src)
	corner := image.Pt((tileSize-width)/2, (tileSize-height)/2)
	slot := image.Rectangle{Min: corner, Max: corner.Add(image.Pt(width, height))}
	draw.Draw(tile, slot, resizer.Scale(img, width, height), image.Point{}, draw.Over)
	return tile
}

func contentWidth(row stitcher.Row) int {
	width := 0
	for _, img := range row.Images {
		width += img.Bounds().Dx()
	}
	return width
}

func widenToFill(row stitcher.Row, spare int) []image.Image {
	content := contentWidth(row)
	available := content + spare

	widths := make([]int, len(row.Images))
	remaining := available
	for i, img := range row.Images {
		widths[i] = img.Bounds().Dx() * available / content
		remaining -= widths[i]
	}
	for i := range remaining {
		widths[i]++
	}

	widened := make([]image.Image, len(row.Images))
	for i, img := range row.Images {
		bounds := img.Bounds()
		widened[i] = img
		if widths[i] != bounds.Dx() {
			widened[i] = resizer.Scale(img, widths[i], bounds.Dy()*widths[i]/bounds.Dx())
		}
	}
	return widened
}
