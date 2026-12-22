package generator

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"
)

func TestReviewCrop(t *testing.T) {
	for _, size := range []image.Point{{17, 1}, {1, 17}} {
		src := image.NewRGBA(image.Rectangle{Max: size})
		center := size.Div(2)
		src.Set(center.X, center.Y, color.White)
		got := resizeAndCropImage(src, 32, 32)
		if r, _, _, _ := got.At(31, 31).RGBA(); r != 65535 {
			t.Errorf("%v: corner red = %d, want white center pixel", size, r)
		}
	}
}

func TestReviewClusters(t *testing.T) {
	pixels := make([]color.Color, 64)
	for i := range pixels {
		pixels[i] = color.Gray{Y: uint8(i)}
	}
	for _, k := range []int{64, 65} {
		got, err := kMeansClustering(t.Context(), pixels, k, 100)
		if err != nil {
			t.Fatal(err)
		}
		seen := map[color.RGBA]bool{}
		for _, c := range got {
			seen[c] = true
		}
		if len(got) != k || len(seen) != 64 {
			t.Errorf("k=%d: got %d colors, %d distinct", k, len(got), len(seen))
		}
	}
}

func TestReviewOffset(t *testing.T) {
	src := image.NewRGBA(image.Rect(-3, -2, -1, 0))
	for _, p := range []image.Point{{-3, -2}, {-2, -2}, {-3, -1}, {-2, -1}} {
		src.Set(p.X, p.Y, color.White)
	}
	if got := averagePooling(src, 2); got.Bounds() != image.Rect(0, 0, 1, 1) || got.At(0, 0) != (color.RGBA{255, 255, 255, 255}) {
		t.Error("pool missed offset pixel")
	}
	if got := laplacianFilter(src); got.At(-3, -2) != (color.RGBA{255, 255, 255, 255}) {
		t.Error("filter missed offset pixel")
	}
}

func TestReviewSaveFailure(t *testing.T) {
	for _, policy := range []string{"overwrite", "skip", "error"} {
		t.Run(policy, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "out.png")
			want := 0
			if policy == "overwrite" {
				if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
					t.Fatal(err)
				}
				want = 1
			}
			if err := saveImageToFile(image.NewRGBA(image.Rectangle{}), path, policy); err == nil {
				t.Fatal("expected PNG encoding failure")
			}
			if want == 1 {
				if data, err := os.ReadFile(path); err != nil || string(data) != "original" {
					t.Errorf("original lost: %q, %v", data, err)
				}
			}
			if files, err := os.ReadDir(dir); err != nil || len(files) != want {
				t.Errorf("unexpected files: %v, %v", files, err)
			}
		})
	}
}
