package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanDirectory(t *testing.T) {
	// Create temp dir with test files
	tmpDir := t.TempDir()

	// Create test files
	os.WriteFile(filepath.Join(tmpDir, "image1.jpg"), []byte("fake"), 0644)
	os.WriteFile(filepath.Join(tmpDir, "image2.png"), []byte("fake"), 0644)
	os.WriteFile(filepath.Join(tmpDir, "readme.txt"), []byte("text"), 0644)
	os.WriteFile(filepath.Join(tmpDir, ".hidden.jpg"), []byte("fake"), 0644)
	os.Mkdir(filepath.Join(tmpDir, "subdir"), 0755)

	files, err := ScanDirectory(tmpDir)
	if err != nil {
		t.Fatalf("ScanDirectory failed: %v", err)
	}

	// Should find 2 images (jpg and png), not txt or hidden
	if len(files) != 2 {
		t.Errorf("Expected 2 files, got %d: %v", len(files), files)
	}
}

func TestIsSupportedImage(t *testing.T) {
	tests := []struct {
		path     string
		expected bool
	}{
		{"image.jpg", true},
		{"image.jpeg", true},
		{"image.png", true},
		{"image.tiff", true},
		{"image.tif", true},
		{"image.webp", true},
		{"image.bmp", true},
		{"image.gif", true},
		{"image.txt", false},
		{"image", false},
		{"", false},
	}

	for _, tt := range tests {
		result := isSupportedImage(tt.path)
		if result != tt.expected {
			t.Errorf("isSupportedImage(%q) = %v, want %v", tt.path, result, tt.expected)
		}
	}
}
