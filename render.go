package main

import "math"

// Placeholder rendering. Nothing here is the real engine yet: it only proves
// that the framebuffer reaches the screen. The real pieces are marked TODO.

// Render draws one frame into fb.
func Render(fb *Framebuffer, p *Player) {
	drawSky(fb)
	drawFloor(fb)
	drawPlayerMarker(fb, p)

	// TODO(you): cast one ray per screen column (DDA) and draw wall slices.
}

// drawPlayerMarker draws a red dot for the player and a short line showing
// the facing direction. It is a debug aid, not part of the final view.
func drawPlayerMarker(fb *Framebuffer, p *Player) {
	red := Color{R: 255, G: 40, B: 40}
	px, py := int(p.X), int(p.Y)
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			fb.Set(px+dx, py+dy, red)
		}
	}
	for step := 2; step <= 8; step++ {
		fb.Set(
			int(p.X+math.Cos(p.Angle)*float64(step)),
			int(p.Y+math.Sin(p.Angle)*float64(step)),
			red,
		)
	}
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
