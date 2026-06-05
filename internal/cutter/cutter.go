package cutter

import (
	"image"
	"image/draw"
	"sort"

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
func AdjustAndCut(result *stitcher.StitchResult, whitespace, tileSize int) ([]image.Image, error) {
	if len(result.Rows) == 0 {
		return []image.Image{}, nil
	}

	padding := whitespace * 2

	// First, calculate what canvas height we need based on number of rows
	// Each row has height = tileSize
	canvasHeight := len(result.Rows) * tileSize

	// Find the maximum target width across all rows
	maxTargetWidth := 0
	for _, row := range result.Rows {
		targetWidth := ((row.TotalWidth + tileSize - 1) / tileSize) * tileSize
		if targetWidth > maxTargetWidth {
			maxTargetWidth = targetWidth
		}
	}
	if maxTargetWidth == 0 {
		maxTargetWidth = tileSize
	}

	// Create canvas with white background
	canvas := image.NewRGBA(image.Rect(0, 0, maxTargetWidth, canvasHeight))
	for y := 0; y < canvasHeight; y++ {
		for x := 0; x < maxTargetWidth; x++ {
			canvas.Set(x, y, image.White)
		}
	}

	// Process each row
	for rowIdx, row := range result.Rows {
		// Calculate target width for this row (nearest multiple of tileSize)
		targetWidth := ((row.TotalWidth + tileSize - 1) / tileSize) * tileSize
		if targetWidth == 0 {
			targetWidth = tileSize
		}

		// Adjust images in this row
		adjustedImages := adjustRowImages(row.Images, targetWidth, padding)

		// Draw row onto canvas
		yOffset := rowIdx * tileSize
		xOffset := whitespace

		for _, img := range adjustedImages {
			bounds := img.Bounds()
			// Center image vertically in the tile-sized row
			imgHeight := bounds.Dy()
			yPos := yOffset + whitespace + (tileSize-padding-imgHeight)/2
			if yPos < yOffset {
				yPos = yOffset + whitespace
			}

			draw.Draw(canvas, image.Rect(xOffset, yPos, xOffset+bounds.Dx(), yPos+bounds.Dy()),
				img, bounds.Min, draw.Over)
			xOffset += bounds.Dx() + padding
		}
	}

	// Cut into tiles
	return CutIntoTiles(canvas, tileSize)
}

// adjustRowImages crops the widest 30% of images proportionally
func adjustRowImages(images []image.Image, targetWidth, padding int) []image.Image {
	if len(images) == 0 {
		return images
	}

	// Calculate current content width (excluding padding)
	contentWidth := 0
	for _, img := range images {
		contentWidth += img.Bounds().Dx()
	}

	totalPadding := len(images) * padding
	currentTotal := contentWidth + totalPadding

	if currentTotal <= targetWidth {
		return images
	}

	// Need to reduce width
	excess := currentTotal - targetWidth

	// Create slice for sorting
	type imgInfo struct {
		img   image.Image
		width int
		index int
	}

	infos := make([]imgInfo, len(images))
	for i, img := range images {
		infos[i] = imgInfo{img: img, width: img.Bounds().Dx(), index: i}
	}

	// Sort by width descending
	sort.Slice(infos, func(i, j int) bool {
		return infos[i].width > infos[j].width
	})

	// Select widest 30% (ceiling division)
	numToAdjust := (len(images)*30 + 99) / 100
	if numToAdjust == 0 {
		numToAdjust = 1
	}

	// Calculate total width of images to adjust
	widestTotal := 0
	for i := 0; i < numToAdjust && i < len(infos); i++ {
		widestTotal += infos[i].width
	}

	// Calculate crop amount for each
	result := make([]image.Image, len(images))
	for i := 0; i < numToAdjust && i < len(infos); i++ {
		info := infos[i]
		// Proportional crop
		cropAmount := (excess * info.width) / widestTotal
		newWidth := info.width - cropAmount
		if newWidth < 1 {
			newWidth = 1
		}
		result[info.index] = cropImageWidth(info.img, newWidth)
	}

	// Copy unaffected images
	for i := numToAdjust; i < len(infos); i++ {
		result[infos[i].index] = infos[i].img
	}

	return result
}

// cropImageWidth crops an image to a specific width (centered)
func cropImageWidth(img image.Image, newWidth int) image.Image {
	bounds := img.Bounds()
	height := bounds.Dy()
	oldWidth := bounds.Dx()

	if newWidth >= oldWidth {
		return img
	}

	// Calculate start x to center the crop
	startX := (oldWidth - newWidth) / 2

	cropped := image.NewRGBA(image.Rect(0, 0, newWidth, height))
	draw.Draw(cropped, cropped.Bounds(), img, image.Point{bounds.Min.X + startX, bounds.Min.Y}, draw.Src)

	return cropped
}
