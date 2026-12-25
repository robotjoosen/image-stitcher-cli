//go:build linux

package main

import (
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
)

func TestFullPostMemory(t *testing.T) {
	const budgetMB = 450
	bin := filepath.Join(t.TempDir(), "image-stitcher")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	// One 24-megapixel photo, written once; the program reads it many times.
	img := image.NewRGBA(image.Rect(0, 0, 6000, 4000))
	for y := range 4000 {
		for x := range 6000 {
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = byte(x*7+y), byte(x+y*3), byte(x^y), 255
		}
	}
	photo := filepath.Join(t.TempDir(), "photo.jpg")
	f, err := os.Create(photo)
	if err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(f, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	f.Close()
	img = nil
	data, err := os.ReadFile(photo)
	if err != nil {
		t.Fatal(err)
	}

	for mode, count := range map[string]int{"single": 20, "flow": 10} {
		t.Run(mode, func(t *testing.T) {
			in, out := t.TempDir(), filepath.Join(t.TempDir(), "out")
			for i := range count {
				if err := os.WriteFile(filepath.Join(in, fmt.Sprintf("%04d.jpg", i)), data, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command(bin, "--input", in, "--output", out, "--mode", mode,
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
		})
	}
}
