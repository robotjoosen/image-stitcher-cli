package exporter

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"
)

func createTestImage(width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{uint8(x % 256), uint8(y % 256), 0, 255})
		}
	}
	return img
}

func TestExportJPEG(t *testing.T) {
	tmpDir := t.TempDir()
	img := createTestImage(100, 100)

	path := filepath.Join(tmpDir, "test.jpg")
	err := ExportJPEG(img, path, 90)
	if err != nil {
		t.Fatalf("ExportJPEG failed: %v", err)
	}

	// Verify file exists and has content
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("failed to stat output file: %v", err)
	}
	if info.Size() == 0 {
		t.Error("output file is empty")
	}
}

func TestExportMultiple(t *testing.T) {
	tmpDir := t.TempDir()

	images := []image.Image{
		createTestImage(100, 100),
		createTestImage(100, 100),
	}

	err := ExportMultipleJPEG(images, tmpDir, 90)
	if err != nil {
		t.Fatalf("ExportMultipleJPEG failed: %v", err)
	}

	// Check that files were created
	entries, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatalf("failed to read directory: %v", err)
	}

	if len(entries) != 2 {
		t.Errorf("expected 2 files, got %d", len(entries))
	}

	// Verify naming pattern
	for i, entry := range entries {
		expected := ExportFilename(i)
		if entry.Name() != expected {
			t.Errorf("file %d: name = %s, want %s", i, entry.Name(), expected)
		}
	}
}
