package cutter

import (
	"image"
	"testing"

	"image-stitcher/internal/stitcher"
)

func rowOf(widths ...int) stitcher.Row {
	row := stitcher.Row{TotalWidth: 20}
	for _, width := range widths {
		row.Images = append(row.Images, image.NewRGBA(image.Rect(0, 0, width, 1040)))
		row.TotalWidth += width + 20
	}
	return row
}

func TestCutRows(t *testing.T) {
	rows := []stitcher.Row{rowOf(500, 500, 400, 400), rowOf(1040)}

	tiles := CutRows(rows, 20, 20, 1080, 1080)

	if len(tiles) != 3 {
		t.Fatalf("tiles = %d, want 3", len(tiles))
	}
	for i, tile := range tiles {
		if tile.Bounds().Dx() != 1080 || tile.Bounds().Dy() != 1080 {
			t.Errorf("tile %d: size = %v, want 1080x1080", i, tile.Bounds().Size())
		}
	}
}

func TestWidenToFill(t *testing.T) {
	images := widenToFill(rowOf(500, 500, 400, 400), 260)

	for i, want := range []int{573, 573, 457, 457} {
		if got := images[i].Bounds().Dx(); got != want {
			t.Errorf("image %d: width = %d, want %d", i, got, want)
		}
	}
}
