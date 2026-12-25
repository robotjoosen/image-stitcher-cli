package loader

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/draw"
)

const orientationTag = 0x112

func readOrientation(data []byte) int {
	header := tiffData(data)
	if len(header) < 8 {
		return 1
	}
	var order binary.ByteOrder = binary.BigEndian
	if header[0] == 'I' {
		order = binary.LittleEndian
	}

	offset := uint64(order.Uint32(header[4:]))
	if offset+2 > uint64(len(header)) {
		return 1
	}
	count := int(order.Uint16(header[offset:]))
	entries := header[offset+2:]
	for i := 0; i < count && len(entries) >= 12; i++ {
		if order.Uint16(entries) == orientationTag {
			return int(order.Uint16(entries[8:]))
		}
		entries = entries[12:]
	}
	return 1
}

func tiffData(data []byte) []byte {
	if bytes.HasPrefix(data, []byte("II*\x00")) || bytes.HasPrefix(data, []byte("MM\x00*")) {
		return data
	}
	if !bytes.HasPrefix(data, []byte{0xFF, 0xD8}) {
		return nil
	}
	data = data[2:]
	for len(data) >= 4 && data[0] == 0xFF && data[1] != 0xDA {
		end := 2 + int(binary.BigEndian.Uint16(data[2:]))
		if end < 4 || end > len(data) {
			return nil
		}
		if exif, ok := bytes.CutPrefix(data[4:end], []byte("Exif\x00\x00")); ok && data[1] == 0xE1 {
			return tiffData(exif)
		}
		data = data[end:]
	}
	return nil
}

// applyOrientation returns the upright photo. The source is converted to RGBA
// in bands, so no full RGBA copy of it is held next to the rotated result.
func applyOrientation(img image.Image, orientation int) image.Image {
	if orientation < 2 || orientation > 8 {
		return img
	}

	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	size := image.Rect(0, 0, w, h)
	if orientation >= 5 {
		size = image.Rect(0, 0, h, w)
	}
	dst := image.NewRGBA(size)

	const band = 64
	strip := image.NewRGBA(image.Rect(0, 0, w, min(band, h)))
	for y0 := 0; y0 < h; y0 += band {
		rows := min(band, h-y0)
		r := image.Rect(0, 0, w, rows)
		draw.Draw(strip, r, img, image.Pt(bounds.Min.X, bounds.Min.Y+y0), draw.Src)
		for ry := range rows {
			sy := y0 + ry
			for sx := range w {
				var x, y int
				switch orientation {
				case 2:
					x, y = w-1-sx, sy
				case 3:
					x, y = w-1-sx, h-1-sy
				case 4:
					x, y = sx, h-1-sy
				case 5:
					x, y = sy, sx
				case 6:
					x, y = h-1-sy, sx
				case 7:
					x, y = h-1-sy, w-1-sx
				case 8:
					x, y = sy, w-1-sx
				}
				dst.SetRGBA(x, y, strip.RGBAAt(sx, ry))
			}
		}
	}
	return dst
}
