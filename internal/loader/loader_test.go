package loader

import (
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
)

func createTestJPEG(t *testing.T, path string, width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
	defer file.Close()

	if err := jpeg.Encode(file, img, nil); err != nil {
		t.Fatalf("failed to encode test JPEG: %v", err)
	}

	return img
}

func TestLoadImage(t *testing.T) {
	// Create a test JPEG
	tmpDir := t.TempDir()
	testPath := filepath.Join(tmpDir, "test.jpg")
	testImg := createTestJPEG(t, testPath, 100, 100)

	loaded, err := LoadImage(testPath)
	if err != nil {
		t.Fatalf("LoadImage failed: %v", err)
	}

	if loaded.Bounds().Dx() != testImg.Bounds().Dx() {
		t.Errorf("width = %d, want %d", loaded.Bounds().Dx(), testImg.Bounds().Dx())
	}
	if loaded.Bounds().Dy() != testImg.Bounds().Dy() {
		t.Errorf("height = %d, want %d", loaded.Bounds().Dy(), testImg.Bounds().Dy())
	}
}

func TestLoadImage_NotFound(t *testing.T) {
	_, err := LoadImage("/nonexistent/path/image.jpg")
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestLoadImages(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test images
	paths := []string{
		filepath.Join(tmpDir, "test1.jpg"),
		filepath.Join(tmpDir, "test2.jpg"),
	}

	for _, path := range paths {
		createTestJPEG(t, path, 100, 100)
	}

	images, err := LoadImages(paths)
	if err != nil {
		t.Fatalf("LoadImages failed: %v", err)
	}

	if len(images) != 2 {
		t.Errorf("expected 2 images, got %d", len(images))
	}
}
