package main

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// TestFlowPhotoSpan checks random sets: a wide photo is on at most two tiles,
// any other photo on one, and the white between photos stays the same.
func TestFlowPhotoSpan(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	shapes := [][2]int{{6000, 4000}, {4000, 6000}, {4000, 4000}, {6500, 2400}, {2400, 6500}, {7000, 6000}, {4000, 3000}, {1080, 1920}}
	for _, ratio := range ratioNames {
		for _, maxWidth := range []int{0, 5000} {
			for range 100 {
				cfg := planConfig()
				cfg.Ratio, cfg.MaxWidth, cfg.WhitespaceH = ratio, maxWidth, rng.Intn(60)
				var sizes [][2]int
				var list []string
				for range 1 + rng.Intn(20) {
					s := shapes[rng.Intn(len(shapes))]
					sizes = append(sizes, s)
					list = append(list, fmt.Sprintf("%dx%d", s[0], s[1]))
				}
				plan := planFor(t, cfg, strings.Join(list, ","))
				if len(plan.Photos) != len(sizes) {
					t.Fatalf("%d photos planned of %d", len(plan.Photos), len(sizes))
				}
				end := 0
				for i, p := range plan.Photos {
					limit := 1
					if sizes[i][0] > sizes[i][1] {
						limit = 2
					}
					if span := (p.X+p.Width-1)/plan.TileWidth - p.X/plan.TileWidth + 1; span > limit {
						t.Fatalf("%s %v: photo %d is on %d tiles: %+v", ratio, list, i, span, p)
					}
					gap := p.X - end
					newRow := maxWidth > 0 && i > 0 && gap == 2*cfg.WhitespaceH && (end+cfg.WhitespaceH)%plan.TileWidth == 0
					if gap != cfg.WhitespaceH && !newRow {
						t.Fatalf("%s %v: %d px white before photo %d, want %d", ratio, list, gap, i, cfg.WhitespaceH)
					}
					end = p.X + p.Width
				}
				if end+cfg.WhitespaceH != plan.Tiles*plan.TileWidth {
					t.Fatalf("%s %v: strip ends at %d of %d tiles", ratio, list, end, plan.Tiles)
				}
			}
		}
	}
}

// TestFlowKeepsPanoramaWhole: a photo too wide for two tiles is not cropped.
func TestFlowKeepsPanoramaWhole(t *testing.T) {
	plan := planFor(t, planConfig(), "6500x2400")
	want := planPhoto{X: 20, Y: 284, Width: 2120, Height: 782}
	if plan.Tiles != 2 || plan.Photos[0] != want {
		t.Errorf("plan = %+v, want 2 tiles with %+v", plan, want)
	}
}
