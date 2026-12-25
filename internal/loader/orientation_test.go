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
