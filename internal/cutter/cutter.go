package cutter

import (
	"image"
	"image/draw"

	"image-stitcher/internal/layout"
	"image-stitcher/internal/resizer"
)

// NewCanvas is a white canvas of the given number of tiles side by side.
func NewCanvas(tiles, tileWidth, tileHeight int) *image.RGBA {
	canvas := image.NewRGBA(image.Rect(0, 0, tiles*tileWidth, tileHeight))
	draw.Draw(canvas, canvas.Bounds(), image.White, image.Point{}, draw.Src)
	return canvas
}

// Place scales img once, from the original to its planned size, and draws
// the part that is not cropped onto the canvas. originX is the strip
// position of the canvas's left edge.
func Place(canvas *image.RGBA, img image.Image, p layout.Photo, originX int) {
	full := p.Height + p.CropTop + p.CropBottom
	scaled := resizer.Scale(img, p.Width, full)
	x := p.X - originX
	slot := image.Rect(x, p.Y, x+p.Width, p.Y+p.Height)
	draw.Draw(canvas, slot, scaled, image.Pt(0, p.CropTop), draw.Over)
}

// Tiles cuts the canvas into tiles.
func Tiles(canvas *image.RGBA, tileWidth, tileHeight int) []image.Image {
	var tiles []image.Image
	for i := range canvas.Bounds().Dx() / tileWidth {
		tiles = append(tiles, canvas.SubImage(image.Rect(i*tileWidth, 0, (i+1)*tileWidth, tileHeight)))
	}
	return tiles
}

func SingleTile(img image.Image, whitespaceH, whitespaceV, tileWidth, tileHeight int) image.Image {
	bounds := img.Bounds()
	width, height, x, y := layout.Single(bounds.Dx(), bounds.Dy(), whitespaceH, whitespaceV, tileWidth, tileHeight)

	tile := image.NewRGBA(image.Rect(0, 0, tileWidth, tileHeight))
	draw.Draw(tile, tile.Bounds(), image.White, image.Point{}, draw.Src)
	corner := image.Pt(x, y)
	slot := image.Rectangle{Min: corner, Max: corner.Add(image.Pt(width, height))}
	draw.Draw(tile, slot, resizer.Scale(img, width, height), image.Point{}, draw.Over)
	return tile
}
