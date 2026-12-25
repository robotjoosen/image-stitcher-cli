package cutter

import (
	"image"
	"image/draw"

	"image-stitcher/internal/resizer"
	"image-stitcher/internal/stitcher"
)

func CutRows(rows []stitcher.Row, whitespaceH, whitespaceV, tileWidth, tileHeight int) []image.Image {
	var tiles []image.Image
	for _, row := range rows {
		tilesInRow := (row.TotalWidth + tileWidth - 1) / tileWidth
		canvas := image.NewRGBA(image.Rect(0, 0, tilesInRow*tileWidth, tileHeight))
		draw.Draw(canvas, canvas.Bounds(), image.White, image.Point{}, draw.Src)

		x := whitespaceH
		for _, img := range widenToFill(row, canvas.Bounds().Dx()-row.TotalWidth) {
			bounds := img.Bounds()
			slot := image.Rect(x, whitespaceV, x+bounds.Dx(), tileHeight-whitespaceV)
			cropTop := (bounds.Dy() - slot.Dy()) / 2
			draw.Draw(canvas, slot, img, bounds.Min.Add(image.Pt(0, cropTop)), draw.Over)
			x += bounds.Dx() + whitespaceH
		}

		for i := range tilesInRow {
			tile := image.Rect(i*tileWidth, 0, (i+1)*tileWidth, tileHeight)
			tiles = append(tiles, canvas.SubImage(tile))
		}
	}
	return tiles
}

func SingleTile(img image.Image, whitespaceH, whitespaceV, tileWidth, tileHeight int) image.Image {
	bounds := img.Bounds()
	maxWidth, maxHeight := tileWidth-2*whitespaceH, tileHeight-2*whitespaceV
	width, height := maxWidth, max(1, bounds.Dy()*maxWidth/bounds.Dx())
	if height > maxHeight {
		width, height = max(1, bounds.Dx()*maxHeight/bounds.Dy()), maxHeight
	}

	tile := image.NewRGBA(image.Rect(0, 0, tileWidth, tileHeight))
	draw.Draw(tile, tile.Bounds(), image.White, image.Point{}, draw.Src)
	corner := image.Pt((tileWidth-width)/2, (tileHeight-height)/2)
	slot := image.Rectangle{Min: corner, Max: corner.Add(image.Pt(width, height))}
	draw.Draw(tile, slot, resizer.Scale(img, width, height), image.Point{}, draw.Over)
	return tile
}

func widenToFill(row stitcher.Row, spare int) []image.Image {
	content := 0
	for _, img := range row.Images {
		content += img.Bounds().Dx()
	}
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
