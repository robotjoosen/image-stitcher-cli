// Package layout is the one calculation of where photos land. The run and
// the plan both use it, so they cannot drift apart.
package layout

import (
	"math"
	"slices"
)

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

// Row is a stretch of a flow row that starts and ends at a cut: the photos
// [Start, End) fill Tiles tiles from tile FirstTile on.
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

// Rows groups widths into rows, counting the white at both ends of a row;
// each row is a [start, end) range of indexes.
func Rows(widths []int, whitespaceH, maxWidth int) [][2]int {
	var rows [][2]int
	total := 0
	for i, w := range widths {
		if len(rows) == 0 || total+w+whitespaceH > maxWidth {
			rows = append(rows, [2]int{i, i})
			total = whitespaceH
		}
		rows[len(rows)-1][1] = i + 1
		total += w + whitespaceH
	}
	return rows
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
		for _, g := range split(sizes[r[0]:r[1]], widths[r[0]:r[1]], p) {
			for _, photo := range g.photos {
				photo.X += plan.Tiles * p.TileWidth
				plan.Photos = append(plan.Photos, photo)
			}
			end := len(plan.Photos)
			plan.Rows = append(plan.Rows, Row{Start: end - len(g.photos), End: end, FirstTile: plan.Tiles, Tiles: g.tiles})
			plan.Tiles += g.tiles
		}
	}
	return plan
}

// maxGroup limits the photos in one group, and with that the size of a canvas.
const maxGroup = 8

// group is a run of photos that fills whole tiles. X counts from its first tile.
type group struct {
	photos []Photo
	tiles  int
	loss   float64
}

// split divides a row into the groups that together lose the least of the
// photos, where no wide photo is on more than two tiles and no other photo is
// on more than one.
func split(sizes []Size, widths []int, p Params) []group {
	n := len(sizes)
	// best[i] is the least loss for the first i photos, last[i] the group it ends with.
	best, last := make([]float64, n+1), make([]group, n+1)
	for end := 1; end <= n; end++ {
		best[end] = math.Inf(1)
		for start := end - 1; start >= max(0, end-maxGroup); start-- {
			// The white between two groups is shared by the tiles next to the cut.
			left, right := p.WhitespaceH-p.WhitespaceH/2, p.WhitespaceH/2
			if start == 0 {
				left = p.WhitespaceH
			}
			if end == n {
				right = p.WhitespaceH
			}
			for _, g := range groups(sizes[start:end], widths[start:end], left, right, p) {
				if loss := best[start] + g.loss; loss < best[end] {
					best[end], last[end] = loss, g
				}
			}
		}
	}
	var out []group
	for end := n; end > 0; end -= len(last[end].photos) {
		out = append(out, last[end])
	}
	slices.Reverse(out)
	return out
}

// groups are the allowed ways to put these photos on whole tiles.
func groups(sizes []Size, widths []int, left, right int, p Params) []group {
	if len(sizes) == 1 {
		out := []group{alone(sizes[0], widths[0], 1, left, right, p)}
		if sizes[0].W > sizes[0].H {
			out = append(out, alone(sizes[0], widths[0], 2, left, right, p))
		}
		return out
	}
	white := left + right + (len(sizes)-1)*p.WhitespaceH
	content := 0
	for _, w := range widths {
		content += w
	}
	tiles := (content + white + p.TileWidth - 1) / p.TileWidth
	g := group{tiles: tiles}
	x := left
	for i, w := range Fill(widths, tiles*p.TileWidth-white-content) {
		span := 1
		if sizes[i].W > sizes[i].H {
			span = 2
		}
		if (x+w-1)/p.TileWidth-x/p.TileWidth >= span {
			return nil
		}
		photo := crop(x, w, widths[i], p)
		g.photos = append(g.photos, photo)
		g.loss += loss(photo.Height, photo.Height+photo.CropTop+photo.CropBottom)
		x += w + p.WhitespaceH
	}
	return []group{g}
}

// alone puts one photo on its own tiles. A photo that is too wide for them
// is kept whole, with more white above and below.
func alone(s Size, width, tiles, left, right int, p Params) group {
	slot := p.TileHeight - 2*p.WhitespaceV
	w := max(1, tiles*p.TileWidth-left-right)
	photo := crop(left, w, width, p)
	if width > w {
		h := min(slot, max(1, ScaledHeight(s.H, s.W, w)))
		photo = Photo{X: left, Y: p.WhitespaceV + (slot-h)/2, Width: w, Height: h}
		return group{photos: []Photo{photo}, tiles: tiles, loss: loss(h, slot)}
	}
	return group{photos: []Photo{photo}, tiles: tiles, loss: loss(slot, slot+photo.CropTop+photo.CropBottom)}
}

// crop widens a photo from its width at slot height to w and cuts off what
// then sticks out at the top and bottom.
func crop(x, w, width int, p Params) Photo {
	slot := p.TileHeight - 2*p.WhitespaceV
	full := ScaledHeight(slot, width, w)
	top := (full - slot) / 2
	return Photo{X: x, Y: p.WhitespaceV, Width: w, Height: slot, CropTop: top, CropBottom: full - slot - top}
}

// loss weighs the unused part of whole. The square makes one heavy crop worse
// than several light ones.
func loss(used, whole int) float64 {
	part := float64(whole-used) / float64(whole)
	return float64(part * part)
}
