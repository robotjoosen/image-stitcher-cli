package main

// withOrientation puts an APP1 segment with the EXIF orientation o (1 to 8)
// after the start of the JPEG.
func withOrientation(jpegData []byte, o byte) []byte {
	// Exif header, big-endian TIFF, one entry: orientation o.
	app1 := []byte("Exif\x00\x00MM\x00*\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x00\x00\x00\x00\x00")
	app1[len(app1)-5] = o
	up := []byte{0xFF, 0xD8, 0xFF, 0xE1, byte((len(app1) + 2) >> 8), byte(len(app1) + 2)}
	return append(append(up, app1...), jpegData[2:]...)
}
