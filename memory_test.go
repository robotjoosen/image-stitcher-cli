//go:build linux

package main

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
)

// The memory tests share one build of the program and one photo. Their four
// measurements run at the same time; each measures its own process.
var (
	memOnce    sync.Once
	memDir     string
	memBin     string
	memPlain   []byte
	memUpright []byte
	memErr     error
)

func TestMain(m *testing.M) {
	code := m.Run()
	if memDir != "" {
		os.RemoveAll(memDir)
	}
	os.Exit(code)
}

func memFixture(t *testing.T) {
	t.Helper()
	memOnce.Do(func() {
		memDir, memErr = os.MkdirTemp("", "memory-test")
		if memErr != nil {
			return
		}
		memBin = filepath.Join(memDir, "image-stitcher")
		if out, err := exec.Command("go", "build", "-o", memBin, ".").CombinedOutput(); err != nil {
			memErr = fmt.Errorf("build: %v\n%s", err, out)
			return
		}
		// One 24-megapixel photo, written once; the program reads it many times.
		img := image.NewRGBA(image.Rect(0, 0, 6000, 4000))
		for y := range 4000 {
			for x := range 6000 {
				i := img.PixOffset(x, y)
				img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = byte(x*7+y), byte(x+y*3), byte(x^y), 255
			}
		}
		var buf bytes.Buffer
		if memErr = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); memErr != nil {
			return
		}
		memPlain = buf.Bytes()
		// APP1 segment: Exif header, big-endian TIFF, one entry: orientation 6.
		app1 := []byte("Exif\x00\x00MM\x00*\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x06\x00\x00\x00\x00\x00\x00")
		up := []byte{0xFF, 0xD8, 0xFF, 0xE1, byte((len(app1) + 2) >> 8), byte(len(app1) + 2)}
		memUpright = append(append(up, app1...), memPlain[2:]...)
	})
	if memErr != nil {
		t.Fatal(memErr)
	}
}

func measurePeak(t *testing.T, data []byte, mode string, count int) {
	t.Helper()
	const budgetMB = 450
	in, out := t.TempDir(), filepath.Join(t.TempDir(), "out")
	for i := range count {
		if err := os.WriteFile(filepath.Join(in, fmt.Sprintf("%04d.jpg", i)), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(memBin, "--input", in, "--output", out, "--mode", mode,
		"--ratio", "portrait", "--max-width", "0")
	cmd.Env = append(os.Environ(), "GOMEMLIMIT=350MiB")
	if o, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("run: %v\n%s", err, o)
	}
	peak := cmd.ProcessState.SysUsage().(*syscall.Rusage).Maxrss / 1024 // KB to MB
	t.Logf("%s: peak %d MB", mode, peak)
	if peak > budgetMB {
		t.Errorf("peak = %d MB, budget %d MB", peak, budgetMB)
	}
}

func runMemoryModes(t *testing.T, upright bool) {
	t.Parallel()
	memFixture(t)
	data := memPlain
	if upright {
		data = memUpright
	}
	for mode, count := range map[string]int{"single": 20, "flow": 10} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			measurePeak(t, data, mode, count)
		})
	}
}

func TestFullPostMemory(t *testing.T) { runMemoryModes(t, false) }

// TestUprightPostMemory uses photos saved with EXIF orientation 6.
func TestUprightPostMemory(t *testing.T) { runMemoryModes(t, true) }
