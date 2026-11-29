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
