package stitcher

import (
	"image"

	"image-stitcher/internal/layout"
)

type Row struct {
	Images     []image.Image
	TotalWidth int
}

func GroupRows(images []image.Image, whitespaceH, maxWidth int) []Row {
	widths := make([]int, len(images))
	for i, img := range images {
		widths[i] = img.Bounds().Dx()
	}
	var rows []Row
	for _, r := range layout.Rows(widths, whitespaceH, maxWidth) {
		rows = append(rows, Row{Images: images[r[0]:r[1]], TotalWidth: layout.RowTotal(widths[r[0]:r[1]], whitespaceH)})
	}
	return rows
}
