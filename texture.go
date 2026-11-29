package main

import (
	"fmt"
	"image/png"
	"os"
)

type Texture struct {
	W, H int
	Data []Color
}

func NewTexture(w, h int) *Texture {
	return &Texture{W: w, H: h, Data: make([]Color, w*h)}
}

func (t *Texture) Set(x, y int, c Color) {
	t.Data[x*t.H+y] = c
}

func (t *Texture) Get(x, y int) Color {
	return t.Data[x*t.H+y]
}

func (t *Texture) GetColumn(x int) []Color {
	return t.Data[x*t.H : (x+1)*t.H]
}

func (t *Texture) GetRow(y int) []Color {
	return t.Data[y*t.W : (y+1)*t.W]
}

func (t *Texture) GetPixel(x, y int) Color {
	return t.Data[x*t.H+y]
}

// Textures loaded by loadTextures. They are package variables so the
// renderer can reach them without passing them through every call.
var WallTexture, FloorTexture Texture

// loadTextures reads the wall and floor PNGs. Call it once at startup.
func loadTextures() error {
	if err := WallTexture.FromFile("wall.png"); err != nil {
		return err
	}
	return FloorTexture.FromFile("floor.png")
}

// FromFile loads a PNG into the texture. The image size sets W and H. Pixels
// are stored column by column, so GetColumn returns one contiguous column.
func (t *Texture) FromFile(filename string) error {
	f, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	img, err := png.Decode(f)
	if err != nil {
		return fmt.Errorf("decode %s: %w", filename, err)
	}

	b := img.Bounds()
	t.W, t.H = b.Dx(), b.Dy()
	t.Data = make([]Color, t.W*t.H)
	for x := 0; x < t.W; x++ {
		for y := 0; y < t.H; y++ {
			r, g, bl, _ := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			t.Data[x*t.H+y] = Color{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(bl >> 8)}
		}
	}
	return nil
}
