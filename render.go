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
		hWall := true
		var rayX, rayY float64
		for rayLength < 100 {
			rayX = p.X + rayLength*math.Cos(angle)
			rayY = p.Y + rayLength*math.Sin(angle)
			if m.IsWall(int(rayX), int(rayY)) {
				// The face lies along X if the ray crossed a row boundary
				// on its last step; compare with the position one step back.
				prevY := rayY - 0.01*math.Sin(angle)
				hWall = int(prevY) != int(rayY)
				break
			}
			rayLength += 0.01
		}
		var frac float64
		if hWall {
			frac = rayX - math.Floor(rayX)
			if math.Sin(angle) > 0 {
				frac = 1 - frac
			}
		} else {
			frac = rayY - math.Floor(rayY)
			if math.Cos(angle) < 0 {
				frac = 1 - frac
			}
		}

		// 4 texture repeats across one block; the column index wraps at the
		// texture width.
		texX := int(frac*4*float64(WallTexture.W)) % WallTexture.W
		col := WallTexture.GetColumn(texX)

		// Correct the fisheye effect: measure distance along the view
		// direction, not along each ray.
		rayLength *= math.Cos(angle - p.Angle)
		wallHeight := 120. / rayLength
		for y := 0; y < int(wallHeight); y++ {
			// One texture repeat up the wall: texY spans the full height.
			texY := y * WallTexture.H / int(wallHeight)
			px := col[texY]
			fb.Set(x, fb.H/2+y-int(wallHeight/2), Color{
				R: uint8(math.Max(0, math.Min(255, float64(px.R)*wallHeight/120))),
				G: uint8(math.Max(0, math.Min(255, float64(px.G)*wallHeight/120))),
				B: uint8(math.Max(0, math.Min(255, float64(px.B)*wallHeight/120))),
			})
		}
	}
}
