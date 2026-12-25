package exporter

import (
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io/fs"
	"os"
	"path/filepath"
)

func ExportJPEG(img image.Image, path string, quality int) error {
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

func EnsureNoTiles(outputDir string) error {
	entries, err := os.ReadDir(outputDir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to read output directory: %w", err)
	}
	for _, entry := range entries {
		if ok, _ := filepath.Match("export_*.jpg", entry.Name()); ok {
			return fmt.Errorf("%s already contains tiles from an earlier run (%s); remove them or choose another --output", outputDir, entry.Name())
		}
	}
	return nil
}

func ExportFilename(index int) string {
	return fmt.Sprintf("export_%04d.jpg", index)
}

func ExportMultipleJPEG(images []image.Image, outputDir string, quality int) error {
	return ExportFrom(images, 0, outputDir, quality)
}

// ExportFrom writes images as tiles numbered from first.
func ExportFrom(images []image.Image, first int, outputDir string, quality int) error {
	for i, img := range images {
		i += first
		filename := ExportFilename(i)
		path := filepath.Join(outputDir, filename)
		if err := ExportJPEG(img, path, quality); err != nil {
			return fmt.Errorf("failed to export image %d: %w", i, err)
		}
	}
	return nil
}
