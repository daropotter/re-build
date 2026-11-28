package main

// Placeholder rendering. Nothing here is the real engine yet: it only proves
// that the framebuffer reaches the screen. The real pieces are marked TODO.

// Render draws one frame into fb.
func Render(fb *Framebuffer, m *Map, p *Player) {
	drawSky(fb)
	drawFloor(fb)
	drawMinimap(fb, m, p, 4, 4)

	// TODO(you): cast one ray per screen column (DDA) and draw wall slices.
}

// drawSky fills the top half with a vertical gradient as a placeholder.
func drawSky(fb *Framebuffer) {
	horizon := fb.H / 2
	for y := 0; y < horizon; y++ {
		t := uint8(y * 255 / horizon)
		c := Color{R: 30 + t/4, G: 40 + t/3, B: 90 + t/2}
		for x := 0; x < fb.W; x++ {
			fb.Set(x, y, c)
		}
	}
}

// drawFloor draws a flat checkerboard in the bottom half as a placeholder
// for textures. It is not perspective-correct yet.
func drawFloor(fb *Framebuffer) {
	const cell = 16
	horizon := fb.H / 2
	for y := horizon; y < fb.H; y++ {
		for x := 0; x < fb.W; x++ {
			c := Color{R: 90, G: 70, B: 50}
			if ((x/cell)+(y/cell))%2 == 0 {
				c = Color{R: 140, G: 110, B: 80}
			}
			fb.Set(x, y, c)
		}
	}
}
