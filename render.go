package main

import "math"

// Placeholder rendering. Nothing here is the real engine yet: it only proves
// that the framebuffer reaches the screen. The real pieces are marked TODO.

// Render draws one frame into fb.
func Render(fb *Framebuffer, m *Map, p *Player) {
	drawSky(fb)
	drawFloor(fb)
	drawWalls(fb, m, p)
	drawMinimap(fb, m, p, 4, 4)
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

func drawWalls(fb *Framebuffer, m *Map, p *Player) {
	fov := math.Pi / 3
	for x := 0; x < fb.W; x++ {
		angle := p.Angle + fov/2*(float64(x)-float64(fb.W)/2)/float64(fb.W)
		rayLength := 0.
		for rayLength < 100 {
			rayX := p.X + rayLength*math.Cos(angle)
			rayY := p.Y + rayLength*math.Sin(angle)
			if m.IsWall(int(rayX), int(rayY)) {
				break
			}
			rayLength += 0.01
		}
		// Correct the fisheye effect: measure distance along the view
		// direction, not along each ray.
		rayLength *= math.Cos(angle - p.Angle)
		wallHeight := 100. / rayLength
		for y := 0; y < int(wallHeight); y++ {
			fb.Set(x, fb.H/2+y-int(wallHeight/2), Color{R: uint8(math.Max(0, math.Min(255, 255.*wallHeight/100))), G: 0, B: 0})
		}
	}
}
