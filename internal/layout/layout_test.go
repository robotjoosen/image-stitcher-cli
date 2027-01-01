package layout

import (
	"math"
	"reflect"
	"testing"
)

func TestScaledWidth(t *testing.T) {
	// 6000*1000/4000 = 1500; 1*100/1000 = 0, kept at 1 pixel
	if got := ScaledWidth(6000, 4000, 1000); got != 1500 {
		t.Errorf("ScaledWidth = %d, want 1500", got)
	}
	if got := ScaledWidth(1, 1000, 100); got != 1 {
		t.Errorf("ScaledWidth of a 1 pixel wide photo = %d, want 1", got)
	}
}

func TestScaledHeight(t *testing.T) {
	tests := []struct{ h, from, to, want int }{
		{4000, 6000, 1500, 1000}, // 4000*1500/6000
		{1210, 1815, 980, 653},   // 1185800/1815 = 653.3, rounded down
		{3, 2, 1, 1},             // 3*1/2 = 1.5, rounded down
	}
	for _, tt := range tests {
		if got := ScaledHeight(tt.h, tt.from, tt.to); got != tt.want {
			t.Errorf("ScaledHeight(%d,%d,%d) = %d, want %d", tt.h, tt.from, tt.to, got, tt.want)
		}
	}
}

func TestRows(t *testing.T) {
	tests := []struct {
		name        string
		widths      []int
		white, maxW int
		want        [][2]int
	}{
		{"one photo", []int{70}, 0, 100, [][2]int{{0, 1}}},
		{"one photo wider than the limit", []int{150}, 0, 100, [][2]int{{0, 1}}},
		{"exactly the limit", []int{50, 50}, 0, 100, [][2]int{{0, 2}}},
		{"one pixel wider", []int{50, 51}, 0, 100, [][2]int{{0, 1}, {1, 2}}},
		{"third photo starts a row", []int{50, 50, 1}, 0, 100, [][2]int{{0, 2}, {2, 3}}},
		{"photo of 1 pixel", []int{99, 1, 1}, 0, 100, [][2]int{{0, 2}, {2, 3}}},
	}
	for _, tt := range tests {
		if got := Rows(tt.widths, tt.white, tt.maxW); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: Rows = %v, want %v", tt.name, got, tt.want)
		}
	}
}

// A row of two photos with white 10 on each side and between is
// 10+30+10+40+10 = 100 wide: exactly the limit. The same row with a photo of
// 41 is 101 wide and must start a new row.
func TestRowsCountsTheWhiteOfTheEdges(t *testing.T) {
	if got := Rows([]int{30, 40}, 10, 100); !reflect.DeepEqual(got, [][2]int{{0, 2}}) {
		t.Errorf("exactly the limit: Rows = %v, want one row", got)
	}
	if got := Rows([]int{30, 41}, 10, 100); !reflect.DeepEqual(got, [][2]int{{0, 1}, {1, 2}}) {
		t.Errorf("one pixel wider: Rows = %v, want two rows", got)
	}
}

func TestRowsWidePhotoGetsOwnRow(t *testing.T) {
	tests := []struct {
		name   string
		widths []int
		want   [][2]int
	}{
		{"first", []int{500, 10}, [][2]int{{0, 1}, {1, 2}}},
		{"middle", []int{10, 500, 10}, [][2]int{{0, 1}, {1, 2}, {2, 3}}},
		{"last", []int{10, 500}, [][2]int{{0, 1}, {1, 2}}},
	}
	for _, tt := range tests {
		if got := Rows(tt.widths, 10, 100); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: Rows = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestComputeSpecScenarioRows(t *testing.T) {
	sizes := []Size{{W: 1000, H: 1310}, {W: 1000, H: 1310}}
	tests := []struct {
		limit  int
		xs, ws [2]int
	}{
		// one row: 2060 wide, filled to 2 tiles, so 1050 each
		{2060, [2]int{20, 1090}, [2]int{1050, 1050}},
		// two rows of one tile each, 1040 wide
		{2059, [2]int{20, 1100}, [2]int{1040, 1040}},
	}
	for _, tt := range tests {
		p := Params{TileWidth: 1080, TileHeight: 1350, WhitespaceH: 20, WhitespaceV: 20, MaxWidth: tt.limit}
		plan := Compute(sizes, p)
		if len(plan.Photos) != 2 {
			t.Fatalf("limit %d: %d photos, want 2", tt.limit, len(plan.Photos))
		}
		for i, ph := range plan.Photos {
			if ph.X != tt.xs[i] || ph.Width != tt.ws[i] {
				t.Errorf("limit %d: photo %d at x %d width %d, want x %d width %d",
					tt.limit, i, ph.X, ph.Width, tt.xs[i], tt.ws[i])
			}
		}
	}
}

// With no white, two photos of 500 add up to exactly 1000: one row at
// limit 1000, two rows at 999.
func TestComputeLimitEdgeWithoutWhite(t *testing.T) {
	sizes := []Size{{W: 500, H: 1000}, {W: 500, H: 1000}}
	tests := []struct {
		limit int
		xs    [2]int
		ws    [2]int
	}{
		{1000, [2]int{0, 500}, [2]int{500, 500}},
		{999, [2]int{0, 1000}, [2]int{1000, 1000}},
	}
	for _, tt := range tests {
		p := Params{TileWidth: 1000, TileHeight: 1000, MaxWidth: tt.limit}
		plan := Compute(sizes, p)
		if len(plan.Photos) != 2 {
			t.Fatalf("limit %d: %d photos, want 2", tt.limit, len(plan.Photos))
		}
		for i, ph := range plan.Photos {
			if ph.X != tt.xs[i] || ph.Width != tt.ws[i] {
				t.Errorf("limit %d: photo %d at x %d width %d, want x %d width %d",
					tt.limit, i, ph.X, ph.Width, tt.xs[i], tt.ws[i])
			}
		}
	}
}

func TestRowsMaxIntIsOneRow(t *testing.T) {
	want := [][2]int{{0, 3}}
	if got := Rows([]int{1000, 2000, 3000}, 20, math.MaxInt); !reflect.DeepEqual(got, want) {
		t.Errorf("Rows = %v, want %v", got, want)
	}
	sizes := []Size{{W: 1000, H: 1310}, {W: 1000, H: 1310}}
	p := Params{TileWidth: 1080, TileHeight: 1350, WhitespaceH: 20, WhitespaceV: 20, MaxWidth: math.MaxInt}
	plan := Compute(sizes, p)
	if plan.Tiles != 2 || plan.Photos[0].X != 20 || plan.Photos[1].X != 1090 {
		t.Errorf("Compute = %+v, want one row on 2 tiles", plan)
	}
}

func TestFill(t *testing.T) {
	tests := []struct {
		name   string
		widths []int
		spare  int
		want   []int
	}{
		{"no spare", []int{30, 70}, 0, []int{30, 70}},
		{"one photo takes all", []int{1}, 5, []int{6}},
		{"divides evenly", []int{10, 30}, 40, []int{20, 60}},
		// 40 over 3: 10*40/30 = 13 each, one pixel left for the first
		{"spare does not divide", []int{10, 10, 10}, 10, []int{14, 13, 13}},
		// 1*3/2 = 1 each, one pixel left for the first
		{"photos of 1 pixel", []int{1, 1}, 1, []int{2, 1}},
		// 3 left over after 1*100/100 and 99*100/100: none; 1 pixel and 99
		{"1 pixel next to a wide photo", []int{1, 99}, 100, []int{2, 198}},
	}
	for _, tt := range tests {
		got := Fill(tt.widths, tt.spare)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: Fill = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestSingle(t *testing.T) {
	// tile 1000x1250 with white 10 across and 20 down: room for 980x1210
	tests := []struct {
		name string
		w, h int
		want [4]int
	}{
		// 4000*980/6000 = 653.3; x = 20/2; y = (1250-653)/2 = 298.5
		{"landscape", 6000, 4000, [4]int{980, 653, 10, 298}},
		// 980 wide would be 1470 high; so 1210 high and 4000*1210/6000 = 806.6 wide
		{"portrait", 4000, 6000, [4]int{806, 1210, 97, 20}},
		{"square", 1, 1, [4]int{980, 980, 10, 135}},
		{"1 pixel wide", 1, 1000, [4]int{1, 1210, 499, 20}},
	}
	for _, tt := range tests {
		w, h, x, y := Single(tt.w, tt.h, 10, 20, 1000, 1250)
		if got := [4]int{w, h, x, y}; got != tt.want {
			t.Errorf("%s: Single = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestComputeSingleMode(t *testing.T) {
	p := Params{Single: true, WhitespaceH: 10, WhitespaceV: 20, TileWidth: 1000, TileHeight: 1250}
	got := Compute([]Size{{6000, 4000}, {4000, 6000}}, p)
	want := Plan{Tiles: 2, Photos: []Photo{
		{X: 10, Y: 298, Width: 980, Height: 653},
		{X: 1097, Y: 20, Width: 806, Height: 1210},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Compute = %+v, want %+v", got, want)
	}
}

var flowParams = Params{WhitespaceH: 10, WhitespaceV: 20, MaxWidth: 1 << 30, TileWidth: 1000, TileHeight: 1250}

func TestComputeOneLandscapePhoto(t *testing.T) {
	// slot 1210, width at slot height 1815. On one tile (980 wide) it is kept
	// whole, on two tiles (1980) it is widened: 1210*1980/1815 = 1320 high,
	// 55 cut off at the top and 55 at the bottom. Two tiles lose less.
	got := Compute([]Size{{6000, 4000}}, flowParams)
	want := Plan{
		Tiles:  2,
		Photos: []Photo{{X: 10, Y: 20, Width: 1980, Height: 1210, CropTop: 55, CropBottom: 55}},
		Rows:   []Row{{Start: 0, End: 1, FirstTile: 0, Tiles: 2}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Compute = %+v, want %+v", got, want)
	}
}

func TestComputeOnePortraitPhoto(t *testing.T) {
	// width at slot height 4000*1210/6000 = 806; on one tile 980 wide:
	// 1210*980/806 = 1471 high, 261 cut off: 130 at the top, 131 at the bottom.
	got := Compute([]Size{{4000, 6000}}, flowParams)
	want := Plan{
		Tiles:  1,
		Photos: []Photo{{X: 10, Y: 20, Width: 980, Height: 1210, CropTop: 130, CropBottom: 131}},
		Rows:   []Row{{Start: 0, End: 1, FirstTile: 0, Tiles: 1}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Compute = %+v, want %+v", got, want)
	}
}

func TestComputeTwoPhotosShareATile(t *testing.T) {
	// two 50x100 photos on a 100x100 tile without white fit exactly, no crop
	p := Params{MaxWidth: 1 << 30, TileWidth: 100, TileHeight: 100}
	got := Compute([]Size{{50, 100}, {50, 100}}, p)
	want := Plan{
		Tiles:  1,
		Photos: []Photo{{X: 0, Y: 0, Width: 50, Height: 100}, {X: 50, Y: 0, Width: 50, Height: 100}},
		Rows:   []Row{{Start: 0, End: 2, FirstTile: 0, Tiles: 1}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Compute = %+v, want %+v", got, want)
	}
}

func TestComputeMoreRows(t *testing.T) {
	// three squares of 100 on tiles of 100, limit 200: Rows gives [0,2) and
	// [2,3); squares do not gain from sharing, so every one has its own tile
	p := Params{MaxWidth: 200, TileWidth: 100, TileHeight: 100}
	got := Compute([]Size{{10, 10}, {10, 10}, {10, 10}}, p)
	want := Plan{
		Tiles: 3,
		Photos: []Photo{
			{X: 0, Y: 0, Width: 100, Height: 100},
			{X: 100, Y: 0, Width: 100, Height: 100},
			{X: 200, Y: 0, Width: 100, Height: 100},
		},
		Rows: []Row{{0, 1, 0, 1}, {1, 2, 1, 1}, {2, 3, 2, 1}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Compute = %+v, want %+v", got, want)
	}
}

var layouts = map[string]struct {
	sizes []Size
	p     Params
}{
	"one row": {
		[]Size{{6000, 4000}, {4000, 6000}, {3000, 2000}, {1, 1000}, {5000, 5000}, {4000, 6000}},
		Params{WhitespaceH: 20, WhitespaceV: 20, MaxWidth: 1 << 30, TileWidth: 1080, TileHeight: 1350},
	},
	"odd white": {
		[]Size{{6000, 4000}, {4000, 6000}, {3000, 2000}, {4000, 6000}, {4000, 6000}, {2000, 3000}},
		Params{WhitespaceH: 5, WhitespaceV: 7, MaxWidth: 1 << 30, TileWidth: 1000, TileHeight: 1250},
	},
	"several rows": {
		[]Size{{6000, 4000}, {4000, 6000}, {3000, 2000}, {4000, 6000}, {5000, 5000}, {1, 1000}, {6000, 4000}, {4000, 6000}},
		Params{WhitespaceH: 6, WhitespaceV: 5, MaxWidth: 3000, TileWidth: 1000, TileHeight: 1250},
	},
}

func TestComputeRowsFollowEachOther(t *testing.T) {
	for name, l := range layouts {
		plan := Compute(l.sizes, l.p)
		next, tile := 0, 0
		for i, r := range plan.Rows {
			if r.Start != next || r.End <= r.Start || r.FirstTile != tile || r.Tiles < 1 {
				t.Errorf("%s: row %d = %+v, want it to start at photo %d and tile %d", name, i, r, next, tile)
			}
			next, tile = r.End, tile+r.Tiles
		}
		if next != len(l.sizes) || len(plan.Photos) != len(l.sizes) {
			t.Errorf("%s: rows hold %d photos of %d, plan has %d", name, next, len(l.sizes), len(plan.Photos))
		}
		if tile != plan.Tiles {
			t.Errorf("%s: rows hold %d tiles, plan says %d", name, tile, plan.Tiles)
		}
		if name == "several rows" && len(plan.Rows) < 2 {
			t.Errorf("%s: only %d rows", name, len(plan.Rows))
		}
	}
}

func TestComputePhotosFitTheStrip(t *testing.T) {
	for name, l := range layouts {
		plan := Compute(l.sizes, l.p)
		strip := plan.Tiles * l.p.TileWidth
		ws := l.p.WhitespaceH
		for i, ph := range plan.Photos {
			if ph.Width < 1 || ph.Height < 1 || ph.CropTop < 0 || ph.CropBottom < 0 {
				t.Errorf("%s: photo %d = %+v is not a real size", name, i, ph)
			}
			if ph.X < ws || ph.X+ph.Width > strip-ws || ph.Y < l.p.WhitespaceV || ph.Y+ph.Height > l.p.TileHeight-l.p.WhitespaceV {
				t.Errorf("%s: photo %d = %+v is outside the strip %d wide", name, i, ph, strip)
			}
		}
		// the white between photos of one row is --whitespace-h; a row of
		// the flow starts on a fresh white edge, so it adds one on each side
		slot := l.p.TileHeight - 2*l.p.WhitespaceV
		widths := make([]int, len(l.sizes))
		for i, s := range l.sizes {
			widths[i] = ScaledWidth(s.W, s.H, slot)
		}
		for _, r := range Rows(widths, ws, l.p.MaxWidth) {
			for i := r[0] + 1; i < r[1]; i++ {
				prev := plan.Photos[i-1]
				if gap := plan.Photos[i].X - (prev.X + prev.Width); gap != ws {
					t.Errorf("%s: white between photos %d and %d = %d, want %d", name, i-1, i, gap, ws)
				}
			}
		}
		for i := 1; i < len(plan.Photos); i++ {
			prev := plan.Photos[i-1]
			if plan.Photos[i].X < prev.X+prev.Width {
				t.Errorf("%s: photos %d and %d overlap", name, i-1, i)
			}
		}
	}
}
