package exporter

import (
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
)

// ExportJPEG exports an image as a JPEG file
func ExportJPEG(img image.Image, path string, quality int) error {
	// Ensure output directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	options := &jpeg.Options{
		Quality: quality,
	}

	if err := jpeg.Encode(file, img, options); err != nil {
		return fmt.Errorf("failed to encode JPEG: %w", err)
	}

	return nil
}

// ExportFilename generates the filename for an export
func ExportFilename(index int) string {
	return fmt.Sprintf("export_%04d.jpg", index)
}

// ExportMultipleJPEG exports multiple images with sequential naming
func ExportMultipleJPEG(images []image.Image, outputDir string, quality int) error {
	for i, img := range images {
		filename := ExportFilename(i)
		path := filepath.Join(outputDir, filename)
		if err := ExportJPEG(img, path, quality); err != nil {
			return fmt.Errorf("failed to export image %d: %w", i, err)
		}
	}
	return nil
}
