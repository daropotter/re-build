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

// FloorMips holds FloorTexture and its halved copies, largest first. The
// renderer picks a level so one texel is about one screen pixel.
var FloorMips []*Texture

// loadTextures reads the wall and floor PNGs and builds the floor mip chain.
// Call it once at startup.
func loadTextures() error {
	if err := WallTexture.FromFile("wall.png"); err != nil {
		return err
	}
	if err := FloorTexture.FromFile("floor.png"); err != nil {
		return err
	}
	FloorMips = []*Texture{&FloorTexture}
	for {
		last := FloorMips[len(FloorMips)-1]
		if last.W < 2 || last.H < 2 {
			break
		}
		FloorMips = append(FloorMips, last.Downscale())
	}
	return nil
}

// Downscale returns a half-size copy where each pixel is the average of a
// 2x2 block. Sizes must be even; the texture is assumed to be a power of two.
func (t *Texture) Downscale() *Texture {
	d := NewTexture(t.W/2, t.H/2)
	for x := 0; x < d.W; x++ {
		for y := 0; y < d.H; y++ {
			a, b := t.Get(2*x, 2*y), t.Get(2*x+1, 2*y)
			c, e := t.Get(2*x, 2*y+1), t.Get(2*x+1, 2*y+1)
			d.Set(x, y, Color{
				R: uint8((int(a.R) + int(b.R) + int(c.R) + int(e.R)) / 4),
				G: uint8((int(a.G) + int(b.G) + int(c.G) + int(e.G)) / 4),
				B: uint8((int(a.B) + int(b.B) + int(c.B) + int(e.B)) / 4),
			})
		}
	}
	return d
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
