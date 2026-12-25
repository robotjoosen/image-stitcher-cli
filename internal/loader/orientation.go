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

func applyOrientation(img image.Image, orientation int) image.Image {
	if orientation < 2 || orientation > 8 {
		return img
	}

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
