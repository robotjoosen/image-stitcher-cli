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
	"time"
)

// The memory tests share one build of the program and one photo. Each
// measurement runs its own process. At most memSlots of them run at the same
// time, so that a small machine does not run out of memory.
const memSlots = 2

var memSlot = make(chan struct{}, memSlots)

var (
	memOnce    sync.Once
	memDir     string
	memBin     string
	memPlain   []byte
	memUpright []byte // orientation 6
	memFlat    []byte // orientation 1: says it is upright already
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
		memUpright = withOrientation(memPlain, 6)
		memFlat = withOrientation(memPlain, 1)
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
	memSlot <- struct{}{}
	defer func() { <-memSlot }()
	cmd := exec.Command(memBin, "--input", in, "--output", out, "--mode", mode,
		"--ratio", "portrait", "--max-width", "0")
	cmd.Env = append(os.Environ(), "GOMEMLIMIT=350MiB")
	start := time.Now() // after the wait for a slot
	if o, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("run: %v\n%s", err, o)
	}
	elapsed := time.Since(start)
	peak := cmd.ProcessState.SysUsage().(*syscall.Rusage).Maxrss / 1024 // KB to MB
	t.Logf("%s: peak %d MB, took %v", mode, peak, elapsed.Round(time.Millisecond))
	if peak > budgetMB {
		t.Errorf("peak = %d MB, budget %d MB", peak, budgetMB)
	}
}

func runMemoryModes(t *testing.T, data func() []byte, counts map[string]int) {
	t.Parallel()
	memFixture(t)
	photo := data()
	for mode, count := range counts {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			measurePeak(t, photo, mode, count)
		})
	}
}

var fullCounts = map[string]int{"single": 20, "flow": 10}

func TestFullPostMemory(t *testing.T) {
	runMemoryModes(t, func() []byte { return memPlain }, fullCounts)
}

// TestUprightPostMemory uses photos saved with EXIF orientation 6.
func TestUprightPostMemory(t *testing.T) {
	runMemoryModes(t, func() []byte { return memUpright }, fullCounts)
}

// TestFlatPostMemory uses photos that say with EXIF orientation 1 that they
// are upright already.
func TestFlatPostMemory(t *testing.T) {
	runMemoryModes(t, func() []byte { return memFlat }, map[string]int{"single": 5, "flow": 5})
}
