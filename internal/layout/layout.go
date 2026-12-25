// Package layout is the one calculation of where photos land. The run and
// the plan both use it, so they cannot drift apart.
package layout

// Params are the layout options, with MaxWidth already resolved (no 0).
type Params struct {
	Single      bool
	WhitespaceH int
	WhitespaceV int
	MaxWidth    int
	TileWidth   int
	TileHeight  int
}

// Size is a photo size in pixels.
type Size struct{ W, H int }

// Photo is where one photo lands on the strip and what is cut off.
type Photo struct {
	X, Y, Width, Height, CropTop, CropBottom int
}

// Row is a flow row: the photos [Start, End) fill Tiles tiles from tile FirstTile on.
type Row struct {
	Start, End, FirstTile, Tiles int
}

// Plan is the number of tiles and the place of every photo.
type Plan struct {
	Tiles  int
	Photos []Photo
	Rows   []Row // flow mode only
}

// ScaledWidth is the width of a photo scaled to targetHeight.
func ScaledWidth(w, h, targetHeight int) int {
	return max(1, w*targetHeight/h)
}

// Rows groups widths into rows; each row is a [start, end) range of indexes.
func Rows(widths []int, whitespaceH, maxWidth int) [][2]int {
	var rows [][2]int
	total := 0
	for i, w := range widths {
		if len(rows) == 0 || total-whitespaceH+w+whitespaceH > maxWidth {
			rows = append(rows, [2]int{i, i})
			total = whitespaceH
		}
		rows[len(rows)-1][1] = i + 1
		total += w + whitespaceH
	}
	return rows
}

// RowTotal is the width of a row including the white between and around.
func RowTotal(widths []int, whitespaceH int) int {
	total := whitespaceH
	for _, w := range widths {
		total += w + whitespaceH
	}
	return total
}

// Fill widens the widths of a row so that together with spare they fill it.
func Fill(widths []int, spare int) []int {
	content := 0
	for _, w := range widths {
		content += w
	}
	available := content + spare
	out := make([]int, len(widths))
	remaining := available
	for i, w := range widths {
		out[i] = w * available / content
		remaining -= out[i]
	}
	for i := range remaining {
		out[i]++
	}
	return out
}

// ScaledHeight is the height of a photo of height h that goes from width
// from to width to.
func ScaledHeight(h, from, to int) int {
	return h * to / from
}

// Single is the scaled size and the corner of a photo alone on a tile.
func Single(w, h, whitespaceH, whitespaceV, tileWidth, tileHeight int) (width, height, x, y int) {
	maxWidth, maxHeight := tileWidth-2*whitespaceH, tileHeight-2*whitespaceV
	width, height = maxWidth, max(1, h*maxWidth/w)
	if height > maxHeight {
		width, height = max(1, w*maxHeight/h), maxHeight
	}
	return width, height, (tileWidth - width) / 2, (tileHeight - height) / 2
}

// Compute plans the layout for photos of the given sizes.
func Compute(sizes []Size, p Params) Plan {
	if p.Single {
		plan := Plan{Tiles: len(sizes)}
		for i, s := range sizes {
			w, h, x, y := Single(s.W, s.H, p.WhitespaceH, p.WhitespaceV, p.TileWidth, p.TileHeight)
			plan.Photos = append(plan.Photos, Photo{X: i*p.TileWidth + x, Y: y, Width: w, Height: h})
		}
		return plan
	}
	slot := p.TileHeight - 2*p.WhitespaceV
	widths := make([]int, len(sizes))
	for i, s := range sizes {
		widths[i] = ScaledWidth(s.W, s.H, slot)
	}
	var plan Plan
	for _, r := range Rows(widths, p.WhitespaceH, p.MaxWidth) {
		row := widths[r[0]:r[1]]
		tiles := (RowTotal(row, p.WhitespaceH) + p.TileWidth - 1) / p.TileWidth
		wide := Fill(row, tiles*p.TileWidth-RowTotal(row, p.WhitespaceH))
		x := plan.Tiles*p.TileWidth + p.WhitespaceH
		for j, w := range wide {
			full := ScaledHeight(slot, row[j], w)
			top := (full - slot) / 2
			plan.Photos = append(plan.Photos, Photo{X: x, Y: p.WhitespaceV, Width: w, Height: slot, CropTop: top, CropBottom: full - slot - top})
			x += w + p.WhitespaceH
		}
		plan.Rows = append(plan.Rows, Row{Start: r[0], End: r[1], FirstTile: plan.Tiles, Tiles: tiles})
		plan.Tiles += tiles
	}
	return plan
}
