package main

import "testing"

func TestFromFileLoadsPNGColumnMajor(t *testing.T) {
	var tex Texture
	if err := tex.FromFile("wall.png"); err != nil {
		t.Fatalf("FromFile(wall.png): %v", err)
	}
	if tex.W != 256 || tex.H != 256 {
		t.Fatalf("size = %dx%d, want 256x256", tex.W, tex.H)
	}
	if len(tex.Data) != tex.W*tex.H {
		t.Fatalf("len(Data) = %d, want %d", len(tex.Data), tex.W*tex.H)
	}
	if col := tex.GetColumn(10); len(col) != tex.H {
		t.Fatalf("GetColumn length = %d, want %d", len(col), tex.H)
	}
}

func TestFromFileMissingFile(t *testing.T) {
	var tex Texture
	if err := tex.FromFile("does-not-exist.png"); err == nil {
		t.Fatal("expected an error for a missing file")
	}
}

func TestDownscaleAveragesBlocks(t *testing.T) {
	tex := NewTexture(2, 2)
	tex.Set(0, 0, Color{R: 0, G: 0, B: 0})
	tex.Set(1, 0, Color{R: 100, G: 100, B: 100})
	tex.Set(0, 1, Color{R: 200, G: 200, B: 200})
	tex.Set(1, 1, Color{R: 100, G: 100, B: 100})

	half := tex.Downscale()
	if half.W != 1 || half.H != 1 {
		t.Fatalf("size = %dx%d, want 1x1", half.W, half.H)
	}
	if got := half.Get(0, 0); got != (Color{R: 100, G: 100, B: 100}) {
		t.Fatalf("average = %v, want {100 100 100}", got)
	}
}
