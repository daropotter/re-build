package main

import "testing"

func TestFramebufferSetAndClear(t *testing.T) {
	fb := NewFramebuffer(4, 3)

	fb.Clear(Color{R: 10, G: 20, B: 30})
	if got := pixelAt(fb, 0, 0); got != (Color{10, 20, 30}) {
		t.Fatalf("after Clear, pixel (0,0) = %v, want {10 20 30}", got)
	}

	fb.Set(2, 1, Color{R: 255, G: 0, B: 0})
	if got := pixelAt(fb, 2, 1); got != (Color{255, 0, 0}) {
		t.Fatalf("after Set, pixel (2,1) = %v, want {255 0 0}", got)
	}
	if alpha := fb.Pix[(1*fb.W+2)*4+3]; alpha != 255 {
		t.Fatalf("alpha = %d, want 255", alpha)
	}
}

func TestFramebufferSetOutOfBoundsIsIgnored(t *testing.T) {
	fb := NewFramebuffer(2, 2)
	fb.Set(-1, 0, Color{255, 255, 255})
	fb.Set(0, 5, Color{255, 255, 255})
	fb.Set(2, 2, Color{255, 255, 255})
	for _, b := range fb.Pix {
		if b != 0 {
			t.Fatal("out-of-bounds Set wrote to the buffer")
		}
	}
}

func TestRenderFillsSkyAndFloor(t *testing.T) {
	if err := loadTextures(); err != nil {
		t.Fatal(err)
	}
	fb := NewFramebuffer(320, 200)
	m, err := ParseMap(demoRows)
	if err != nil {
		t.Fatal(err)
	}
	Render(fb, m, &Player{X: m.SpawnX, Y: m.SpawnY})

	// Every pixel must be written: alpha is 255 everywhere.
	for i := 3; i < len(fb.Pix); i += 4 {
		if fb.Pix[i] != 255 {
			t.Fatalf("pixel at byte %d not rendered", i)
		}
	}
}

func pixelAt(fb *Framebuffer, x, y int) Color {
	i := (y*fb.W + x) * 4
	return Color{R: fb.Pix[i], G: fb.Pix[i+1], B: fb.Pix[i+2]}
}
