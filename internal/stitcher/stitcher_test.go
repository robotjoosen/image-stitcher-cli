package stitcher

import (
	"image"
	"testing"
)

func TestGroupRows(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 100, 100))
	wide := image.NewGray(image.Rect(0, 0, 500, 100))
	tests := map[string]struct {
		images []image.Image
		want   []int
	}{
		"no images":      {nil, nil},
		"one row":        {[]image.Image{img, img}, []int{230}},
		"wraps":          {[]image.Image{img, img, img}, []int{230, 120}},
		"wider than max": {[]image.Image{wide, img}, []int{520, 120}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			rows := GroupRows(tt.images, 10, 250)
			if len(rows) != len(tt.want) {
				t.Fatalf("rows = %d, want %d", len(rows), len(tt.want))
			}
			for i, row := range rows {
				if row.TotalWidth != tt.want[i] {
					t.Errorf("row %d width = %d, want %d", i, row.TotalWidth, tt.want[i])
				}
			}
		})
	}
}
