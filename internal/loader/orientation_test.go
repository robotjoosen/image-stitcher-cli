package loader

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func tiffHeader(order binary.AppendByteOrder, mark string, value uint16) []byte {
	b := []byte(mark)
	b = order.AppendUint16(b, 42)
	b = order.AppendUint32(b, 8)
	b = order.AppendUint16(b, 1)
	b = order.AppendUint16(b, 0x112)
	b = order.AppendUint16(b, 3)
	b = order.AppendUint32(b, 1)
	b = order.AppendUint16(b, value)
	return order.AppendUint16(b, 0)
}

func withExif(jpegData, exif []byte) []byte {
	payload := append([]byte("Exif\x00\x00"), exif...)
	out := []byte{0xFF, 0xD8, 0xFF, 0xE1}
	out = binary.BigEndian.AppendUint16(out, uint16(len(payload)+2))
	out = append(out, payload...)
	return append(out, jpegData[2:]...)
}

func TestReadOrientation(t *testing.T) {
	little := tiffHeader(binary.LittleEndian, "II", 6)
	big := tiffHeader(binary.BigEndian, "MM", 8)
	tests := map[string]struct {
		data []byte
		want int
	}{
		"tiff little endian": {little, 6},
		"tiff big endian":    {big, 8},
		"jpeg with exif":     {withExif([]byte{0xFF, 0xD8, 0xFF, 0xD9}, big), 8},
		"jpeg without exif":  {[]byte{0xFF, 0xD8, 0xFF, 0xD9}, 1},
		"other format":       {[]byte("\x89PNG\r\n\x1a\n"), 1},
		"empty":              {nil, 1},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := readOrientation(tt.data); got != tt.want {
				t.Errorf("orientation = %d, want %d", got, tt.want)
			}
		})
	}
}

func FuzzReadOrientation(f *testing.F) {
	f.Add(tiffHeader(binary.LittleEndian, "II", 6))
	f.Add(withExif([]byte{0xFF, 0xD8, 0xFF, 0xD9}, tiffHeader(binary.BigEndian, "MM", 8)))
	f.Fuzz(func(t *testing.T, data []byte) { readOrientation(data) })
}

func TestApplyOrientation(t *testing.T) {
	src := image.NewGray(image.Rect(0, 0, 3, 2))
	copy(src.Pix, "abcdef")
	wants := []string{"abc/def", "cba/fed", "fed/cba", "def/abc", "ad/be/cf", "da/eb/fc", "fc/eb/da", "cf/be/ad"}
	for i, want := range wants {
		img := applyOrientation(src, i+1)
		var rows []string
		for y := range img.Bounds().Dy() {
			var row strings.Builder
			for x := range img.Bounds().Dx() {
				row.WriteByte(color.GrayModel.Convert(img.At(x, y)).(color.Gray).Y)
			}
			rows = append(rows, row.String())
		}
		if got := strings.Join(rows, "/"); got != want {
			t.Errorf("orientation %d = %s, want %s", i+1, got, want)
		}
	}
}

func TestLoadImage_RotatedJPEG(t *testing.T) {
	src := image.NewGray(image.Rect(0, 0, 64, 32))
	draw.Draw(src, image.Rect(32, 0, 64, 32), image.White, image.Point{}, draw.Src)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, src, nil); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "phone.jpg")
	data := withExif(buf.Bytes(), tiffHeader(binary.BigEndian, "MM", 6))
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	img, err := LoadImage(path)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 32 || img.Bounds().Dy() != 64 {
		t.Fatalf("size = %v, want 32x64", img.Bounds().Size())
	}
	top := color.GrayModel.Convert(img.At(16, 8)).(color.Gray).Y
	bottom := color.GrayModel.Convert(img.At(16, 56)).(color.Gray).Y
	if top > 20 || bottom < 235 {
		t.Errorf("top = %d, bottom = %d, want black above white", top, bottom)
	}
}

// referenceOrientation is the earlier whole-image implementation.
func referenceOrientation(img image.Image, orientation int) *image.RGBA {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	src := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(src, src.Bounds(), img, bounds.Min, draw.Src)
	size := image.Rect(0, 0, w, h)
	if orientation >= 5 {
		size = image.Rect(0, 0, h, w)
	}
	dst := image.NewRGBA(size)
	for y := range size.Dy() {
		for x := range size.Dx() {
			var sx, sy int
			switch orientation {
			case 2:
				sx, sy = w-1-x, y
			case 3:
				sx, sy = w-1-x, h-1-y
			case 4:
				sx, sy = x, h-1-y
			case 5:
				sx, sy = y, x
			case 6:
				sx, sy = y, h-1-x
			case 7:
				sx, sy = w-1-y, h-1-x
			case 8:
				sx, sy = w-1-y, x
			}
			dst.SetRGBA(x, y, src.RGBAAt(sx, sy))
		}
	}
	return dst
}

func TestApplyOrientationMatchesReference(t *testing.T) {
	// 150x131 spans several bands; YCbCr exercises the conversion path.
	ycc := image.NewYCbCr(image.Rect(3, 5, 153, 136), image.YCbCrSubsampleRatio420)
	for i := range ycc.Y {
		ycc.Y[i] = byte(i * 7)
	}
	for i := range ycc.Cb {
		ycc.Cb[i], ycc.Cr[i] = byte(i*3), byte(i*5)
	}
	for o := 2; o <= 8; o++ {
		got := applyOrientation(ycc, o).(*image.RGBA)
		want := referenceOrientation(ycc, o)
		if got.Rect != want.Rect || !bytes.Equal(got.Pix, want.Pix) {
			t.Errorf("orientation %d differs from the reference", o)
		}
	}
}
