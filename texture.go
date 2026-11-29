package main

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

var LRed = Color{R: 255, G: 128, B: 128}
var Red = Color{R: 255, G: 0, B: 0}
var BrickTexture = Texture{W: 16, H: 16, Data: []Color{
	LRed, LRed, LRed, LRed, LRed, LRed, LRed, LRed, Red, Red, Red, Red, Red, Red, Red, Red,
	LRed, Red, Red, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
	LRed, Red, LRed, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
	LRed, Red, Red, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
	LRed, Red, Red, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
	LRed, Red, Red, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
	LRed, Red, Red, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
	LRed, Red, Red, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
	LRed, Red, Red, Red, Red, Red, Red, Red, LRed, LRed, LRed, LRed, LRed, LRed, LRed, LRed,
	LRed, Red, Red, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
	LRed, Red, Red, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
	LRed, Red, Red, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
	LRed, Red, Red, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
	LRed, Red, Red, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
	LRed, Red, Red, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
	LRed, Red, Red, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
}}

var RightArrowTexture = Texture{W: 16, H: 16, Data: []Color{
	Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red,
	Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red,
	Red, Red, Red, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
	Red, Red, Red, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
	Red, Red, Red, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
	Red, Red, Red, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
	Red, Red, Red, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
	Red, Red, Red, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
	Red, Red, Red, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
	Red, Red, Red, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
	Red, Red, Red, Red, Red, LRed, Red, Red, LRed, Red, Red, LRed, Red, Red, Red, Red,
	Red, Red, Red, Red, Red, Red, LRed, Red, LRed, Red, LRed, Red, Red, Red, Red, Red,
	Red, Red, Red, Red, Red, Red, Red, LRed, LRed, LRed, Red, Red, Red, Red, Red, Red,
	Red, Red, Red, Red, Red, Red, Red, Red, LRed, Red, Red, Red, Red, Red, Red, Red,
	Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red,
	Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red, Red,
}}
