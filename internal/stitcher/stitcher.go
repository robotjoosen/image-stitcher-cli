package stitcher

import "image"

type Row struct {
	Images     []image.Image
	TotalWidth int
}

func GroupRows(images []image.Image, whitespaceH, maxWidth int) []Row {
	var rows []Row
	for _, img := range images {
		width := img.Bounds().Dx() + whitespaceH
		if len(rows) == 0 || rows[len(rows)-1].TotalWidth-whitespaceH+width > maxWidth {
			rows = append(rows, Row{TotalWidth: whitespaceH})
		}
		row := &rows[len(rows)-1]
		row.Images = append(row.Images, img)
		row.TotalWidth += width
	}
	return rows
}
