package loader

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
)

// LoadImage loads an image from a file path
func LoadImage(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		// For TIFF and other formats not in standard library, return helpful error
		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".tiff" || ext == ".tif" || ext == ".webp" || ext == ".bmp" {
			return nil, fmt.Errorf("format %s requires golang.org/x/image package: %w", ext, err)
		}
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	return img, nil
}

// LoadImages loads multiple images from file paths
func LoadImages(paths []string) ([]image.Image, error) {
	images := make([]image.Image, 0, len(paths))

	for _, path := range paths {
		img, err := LoadImage(path)
		if err != nil {
			return nil, fmt.Errorf("failed to load %s: %w", path, err)
		}
		images = append(images, img)
	}

	return images, nil
}
