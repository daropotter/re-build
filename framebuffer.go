package main

// Color is a plain 8-bit RGB color.
type Color struct {
	R, G, B uint8
}

// Framebuffer is a CPU-side RGBA pixel buffer. The game draws into it every
// frame and the window copies it to the screen. Pix holds 4 bytes per pixel
// (R, G, B, A) in row-major order.
type Framebuffer struct {
	W, H int
	Pix  []byte
}

// NewFramebuffer allocates a framebuffer once. Keep it for the whole run so
// the game loop does not allocate per frame.
func NewFramebuffer(w, h int) *Framebuffer {
	return &Framebuffer{
		W:   w,
		H:   h,
		Pix: make([]byte, w*h*4),
	}
}

// Set writes one pixel. Coordinates outside the buffer are ignored.
func (f *Framebuffer) Set(x, y int, c Color) {
	if x < 0 || y < 0 || x >= f.W || y >= f.H {
		return
	}
	i := (y*f.W + x) * 4
	f.Pix[i+0] = c.R
	f.Pix[i+1] = c.G
	f.Pix[i+2] = c.B
	f.Pix[i+3] = 255
}

// Clear fills the whole buffer with one color.
func (f *Framebuffer) Clear(c Color) {
	for i := 0; i < len(f.Pix); i += 4 {
		f.Pix[i+0] = c.R
		f.Pix[i+1] = c.G
		f.Pix[i+2] = c.B
		f.Pix[i+3] = 255
	}
}
