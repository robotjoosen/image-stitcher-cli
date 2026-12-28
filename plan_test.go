package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func planConfig() Config {
	return Config{WhitespaceV: 20, WhitespaceH: 20, MaxWidth: 0, TargetSize: 1080, Ratio: "portrait", Mode: ModeFlow}
}

func planFor(t *testing.T, cfg Config, sizes string) planOutput {
	t.Helper()
	var buf bytes.Buffer
	if err := analyse(cfg, sizes, &buf); err != nil {
		t.Fatal(err)
	}
	var p planOutput
	if err := json.Unmarshal(buf.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	return p
}

// checkSchema validates v against the subset of JSON Schema that
// docs/plan.schema.json uses, and fails on any keyword it does not know.
func checkSchema(t *testing.T, path string, schema map[string]any, v any) {
	t.Helper()
	for key, val := range schema {
		switch key {
		case "$schema", "title":
		case "type":
			ok := false
			switch val {
			case "object":
				_, ok = v.(map[string]any)
			case "array":
				_, ok = v.([]any)
			case "integer":
				f, isNum := v.(float64)
				ok = isNum && f == float64(int64(f))
			default:
				t.Fatalf("%s: unknown type %v", path, val)
			}
			if !ok {
				t.Errorf("%s: not a %v", path, val)
				return
			}
		case "minimum":
			if f, ok := v.(float64); ok && f < val.(float64) {
				t.Errorf("%s: %v below %v", path, f, val)
			}
		case "minItems":
			if a, ok := v.([]any); ok && float64(len(a)) < val.(float64) {
				t.Errorf("%s: too few items", path)
			}
		case "required":
			obj, _ := v.(map[string]any)
			for _, name := range val.([]any) {
				if _, ok := obj[name.(string)]; !ok {
					t.Errorf("%s: missing %v", path, name)
				}
			}
		case "properties":
			obj, _ := v.(map[string]any)
			for name, sub := range val.(map[string]any) {
				if child, ok := obj[name]; ok {
					checkSchema(t, path+"."+name, sub.(map[string]any), child)
				}
			}
		case "additionalProperties":
			if val != false {
				t.Fatalf("%s: unknown additionalProperties %v", path, val)
			}
			obj, _ := v.(map[string]any)
			props := schema["properties"].(map[string]any)
			for name := range obj {
				if _, ok := props[name]; !ok {
					t.Errorf("%s: extra property %s", path, name)
				}
			}
		case "items":
			arr, _ := v.([]any)
			for i, child := range arr {
				checkSchema(t, fmt.Sprintf("%s[%d]", path, i), val.(map[string]any), child)
			}
		default:
			t.Fatalf("%s: schema keyword %q is not known to this check", path, key)
		}
	}
}

func TestPlanMatchesSchema(t *testing.T) {
	data, err := os.ReadFile("docs/plan.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema map[string]any
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{ModeFlow, ModeSingle} {
		cfg := planConfig()
		cfg.Mode = mode
		var buf bytes.Buffer
		if err := analyse(cfg, "6000x4000,4000x6000", &buf); err != nil {
			t.Fatal(err)
		}
		var v any
		dec := json.NewDecoder(&buf)
		if err := dec.Decode(&v); err != nil {
			t.Fatal(err)
		}
		if dec.More() {
			t.Error("more than one JSON value on stdout")
		}
		checkSchema(t, mode, schema, v)
	}

	cfg := planConfig()
	cfg.Ratio, cfg.MaxWidth = "portrait", 21600
	p := planFor(t, cfg, "6000x4000")
	if p.Tiles != 2 || p.Photos[0].X != 20 {
		t.Errorf("plan = %+v", p)
	}
	if p.Photos[0].Width != 2120 || p.Photos[0].Height != 1310 || p.Photos[0].Y != 20 {
		t.Errorf("photo = %+v", p.Photos[0])
	}
}

func TestPlanContractExample(t *testing.T) {
	p := planFor(t, planConfig(), "6000x4000,4000x6000")
	want := planOutput{1080, 1350, 3, []planPhoto{{20, 20, 2130, 1310, 55, 55}, {2170, 20, 1050, 1310, 132, 133}}}
	if fmt.Sprint(p) != fmt.Sprint(want) {
		t.Errorf("plan = %+v, want %+v", p, want)
	}
}

func TestPlanTouchesNoFiles(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	cfg := planConfig()
	cfg.Output = filepath.Join(dir, "out")
	cfg.Quality = 0
	var buf bytes.Buffer
	if err := analyse(cfg, "6000x4000", &buf); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Errorf("folder not empty: %v", entries)
	}
}

func TestPlanRejectsBadSizes(t *testing.T) {
	tests := map[string]string{"6000": "6000", "0x4000": "0x4000", "6000x4000,axb": "axb", "": "--analyse", "1x-2": "1x-2", "6000x4000,": `""`, "6000x4000, 4000x6000": `" 4000x6000"`}
	for sizes, named := range tests {
		err := analyse(planConfig(), sizes, &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), named) {
			t.Errorf("%q: err = %v, want one naming %s", sizes, err, named)
		}
	}
}

func TestPlanIsFast(t *testing.T) {
	var parts []string
	for i := range 40 {
		parts = append(parts, fmt.Sprintf("%dx%d", 6000-i*7, 4000+i*13))
	}
	start := time.Now()
	if err := analyse(planConfig(), strings.Join(parts, ","), &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if d := time.Since(start); d > 100*time.Millisecond {
		t.Errorf("plan took %v", d)
	}
}

func near(a, b color.Color) bool {
	ar, ag, ab, _ := a.RGBA()
	br, bg, bb, _ := b.RGBA()
	d := func(x, y uint32) bool { return x/257+25 > y/257 && y/257+25 > x/257 }
	return d(ar, br) && d(ag, bg) && d(ab, bb)
}

func TestRunMatchesPlan(t *testing.T) {
	colors := []color.RGBA{{220, 0, 0, 255}, {0, 200, 0, 255}, {0, 0, 220, 255}, {200, 0, 200, 255}, {0, 200, 200, 255}}
	sizes := []image.Point{{300, 200}, {200, 300}, {300, 200}, {120, 400}, {500, 300}}
	cases := map[string]Config{
		"one row":  {Mode: ModeFlow, MaxWidth: 0, WhitespaceH: 4, WhitespaceV: 4, TargetSize: 100, Ratio: "portrait"},
		"two rows": {Mode: ModeFlow, MaxWidth: 300, WhitespaceH: 6, WhitespaceV: 5, TargetSize: 100, Ratio: "portrait"},
		"single":   {Mode: ModeSingle, MaxWidth: 300, WhitespaceH: 6, WhitespaceV: 5, TargetSize: 100, Ratio: "portrait"},
	}
	for name, cfg := range cases {
		t.Run(name, func(t *testing.T) {
			cfg.Input, cfg.Output, cfg.Quality = t.TempDir(), filepath.Join(t.TempDir(), "out"), 100
			var list []string
			for i, s := range sizes {
				writePNG(t, filepath.Join(cfg.Input, fmt.Sprintf("%d.png", i)), s.X, s.Y, colors[i])
				list = append(list, fmt.Sprintf("%dx%d", s.X, s.Y))
			}
			plan := planFor(t, cfg, strings.Join(list, ","))
			if err := run(cfg); err != nil {
				t.Fatal(err)
			}
			files := readDir(t, cfg.Output)
			if len(files) != plan.Tiles {
				t.Fatalf("tiles = %d, plan says %d", len(files), plan.Tiles)
			}
			strip := image.NewRGBA(image.Rect(0, 0, plan.Tiles*plan.TileWidth, plan.TileHeight))
			for i := range plan.Tiles {
				img, err := jpeg.Decode(bytes.NewReader(files[fmt.Sprintf("export_%04d.jpg", i)]))
				if err != nil {
					t.Fatal(err)
				}
				for y := range plan.TileHeight {
					for x := range plan.TileWidth {
						strip.Set(i*plan.TileWidth+x, y, img.At(x, y))
					}
				}
			}
			inside := func(x, y int) int {
				for i, p := range plan.Photos {
					if image.Pt(x, y).In(image.Rect(p.X, p.Y, p.X+p.Width, p.Y+p.Height)) {
						return i
					}
				}
				return -1
			}
			for y := range plan.TileHeight {
				for x := range strip.Bounds().Dx() {
					got := strip.At(x, y)
					// skip pixels next to an edge, where scaling blends colours
					edge := false
					for dy := -2; dy <= 2 && !edge; dy++ {
						for dx := -2; dx <= 2; dx++ {
							if inside(x+dx, y+dy) != inside(x, y) {
								edge = true
								break
							}
						}
					}
					if edge {
						continue
					}
					var want color.Color = color.White
					if i := inside(x, y); i >= 0 {
						want = colors[i]
					}
					if !near(got, want) {
						t.Fatalf("pixel %d,%d = %v, want %v", x, y, got, want)
					}
				}
			}
		})
	}
}

func TestPlanRejectsSpaceInList(t *testing.T) {
	err := analyse(planConfig(), "6000x4000, 4000x6000", &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), `" 4000x6000"`) || !strings.Contains(err.Error(), "spaces are not allowed") {
		t.Errorf("err = %v, want one naming the size with its space and saying spaces are not allowed", err)
	}
}

// stripedPNG writes a photo of one colour with a black strip along its top
// and bottom, each a fraction of its height.
func stripedPNG(t *testing.T, path string, width, height, strip int, body color.RGBA) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		c := body
		if y < strip || y >= height-strip {
			c = color.RGBA{0, 0, 0, 255}
		}
		for x := range width {
			img.Set(x, y, c)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func dist(a, b color.Color) float64 {
	ar, ag, ab, _ := a.RGBA()
	br, bg, bb, _ := b.RGBA()
	d := func(x, y uint32) float64 { return (float64(x) - float64(y)) / 257 }
	return d(ar, br)*d(ar, br) + d(ag, bg)*d(ag, bg) + d(ab, bb)*d(ab, bb)
}

// edgeAt is the first of n pixels (from pixel(0), with from and to the colours
// either side) that lies closer to to than to from: the halfway point of the
// blend that scaling makes. It is -1 when there is none.
func edgeAt(n int, pixel func(int) color.Color, from, to color.Color) int {
	for i := range n {
		if c := pixel(i); dist(c, to) < dist(c, from) {
			return i
		}
	}
	return -1
}

func TestRunMatchesPlanEdges(t *testing.T) {
	colors := []color.RGBA{{220, 0, 0, 255}, {0, 200, 0, 255}, {0, 0, 220, 255}, {200, 0, 200, 255}, {0, 200, 200, 255}}
	sizes := []image.Point{{300, 200}, {200, 300}, {300, 200}, {120, 400}, {500, 300}}
	const stripFraction = 0.4
	cases := map[string]Config{
		"one row":  {Mode: ModeFlow, MaxWidth: 0, WhitespaceH: 4, WhitespaceV: 4, TargetSize: 100, Ratio: "portrait"},
		"two rows": {Mode: ModeFlow, MaxWidth: 300, WhitespaceH: 6, WhitespaceV: 5, TargetSize: 100, Ratio: "portrait"},
		"single":   {Mode: ModeSingle, MaxWidth: 300, WhitespaceH: 6, WhitespaceV: 5, TargetSize: 100, Ratio: "portrait"},
	}
	for name, cfg := range cases {
		t.Run(name, func(t *testing.T) {
			cfg.Input, cfg.Output, cfg.Quality = t.TempDir(), filepath.Join(t.TempDir(), "out"), 100
			var list []string
			for i, s := range sizes {
				stripedPNG(t, filepath.Join(cfg.Input, fmt.Sprintf("%d.png", i)), s.X, s.Y, int(float64(s.Y)*stripFraction), colors[i])
				list = append(list, fmt.Sprintf("%dx%d", s.X, s.Y))
			}
			plan := planFor(t, cfg, strings.Join(list, ","))
			if err := run(cfg); err != nil {
				t.Fatal(err)
			}
			files := readDir(t, cfg.Output)
			strip := image.NewRGBA(image.Rect(0, 0, plan.Tiles*plan.TileWidth, plan.TileHeight))
			for i := range plan.Tiles {
				img, err := jpeg.Decode(bytes.NewReader(files[fmt.Sprintf("export_%04d.jpg", i)]))
				if err != nil {
					t.Fatal(err)
				}
				for y := range plan.TileHeight {
					for x := range plan.TileWidth {
						strip.Set(i*plan.TileWidth+x, y, img.At(x, y))
					}
				}
			}
			white, black := color.Color(color.White), color.Color(color.RGBA{0, 0, 0, 255})
			off := func(got, want int) bool { return got < want-1 || got > want+1 }
			bigCrop := false
			for i, p := range plan.Photos {
				midY, midX := p.Y+p.Height/2, p.X+p.Width/2
				// the sides: from white to the photo and back to white
				left := edgeAt(p.Width, func(k int) color.Color { return strip.At(p.X-3+k, midY) }, white, colors[i]) - 3
				right := p.X + p.Width + 3 - edgeAt(p.Width, func(k int) color.Color { return strip.At(p.X+p.Width+3-1-k, midY) }, white, colors[i])
				if off(p.X+left, p.X) || off(right, p.X+p.Width) {
					t.Errorf("photo %d: sides at %d and %d, plan says %d and %d", i, p.X+left, right, p.X, p.X+p.Width)
				}
				// the top and bottom of the photo, and the strip that is left
				full := float64(p.Height + p.CropTop + p.CropBottom)
				wantTop := stripFraction*full - float64(p.CropTop)
				wantBottom := stripFraction*full - float64(p.CropBottom)
				if p.CropTop > 2 || p.CropBottom > 2 {
					bigCrop = true
				}
				if wantTop < 3 || wantBottom < 3 {
					continue // the strip is cropped away; the crop is proved by the others
				}
				top := edgeAt(p.Height, func(k int) color.Color { return strip.At(midX, p.Y-3+k) }, white, black) - 3
				bottom := edgeAt(p.Height, func(k int) color.Color { return strip.At(midX, p.Y+p.Height+3-1-k) }, white, black)
				bottom = p.Y + p.Height + 3 - bottom
				if off(p.Y+top, p.Y) || off(bottom, p.Y+p.Height) {
					t.Errorf("photo %d: top and bottom at %d and %d, plan says %d and %d", i, p.Y+top, bottom, p.Y, p.Y+p.Height)
				}
				if p.CropTop == 0 && p.CropBottom == 0 {
					continue
				}
				body := edgeAt(p.Height, func(k int) color.Color { return strip.At(midX, p.Y+k) }, black, colors[i])
				bodyEnd := edgeAt(p.Height, func(k int) color.Color { return strip.At(midX, p.Y+p.Height-1-k) }, black, colors[i])
				gotTop, gotBottom := float64(body), float64(bodyEnd)
				if gotTop-wantTop > 1.5 || wantTop-gotTop > 1.5 || gotBottom-wantBottom > 1.5 || wantBottom-gotBottom > 1.5 {
					t.Errorf("photo %d: strip left at the top and bottom is %v and %v, the plan (crop %d and %d) gives %.1f and %.1f",
						i, gotTop, gotBottom, p.CropTop, p.CropBottom, wantTop, wantBottom)
				}
			}
			if cfg.Mode == ModeFlow && !bigCrop {
				t.Error("no photo has a crop above 2 pixels")
			}
		})
	}
}
