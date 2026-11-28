package main

import "math"

// tilePx is how many framebuffer pixels one map tile takes on the minimap.
const tilePx = 6

// drawMinimap draws the map from above in the corner of the frame, with the
// player as a red dot. Debug aid only; the final view is first-person.
func drawMinimap(fb *Framebuffer, m *Map, p *Player, ox, oy int) {
	wallC := Color{R: 200, G: 200, B: 210}
	floorC := Color{R: 25, G: 25, B: 35}
	for ty := 0; ty < m.H; ty++ {
		for tx := 0; tx < m.W; tx++ {
			c := floorC
			if m.IsWall(tx, ty) {
				c = wallC
			}
			for dy := 0; dy < tilePx; dy++ {
				for dx := 0; dx < tilePx; dx++ {
					fb.Set(ox+tx*tilePx+dx, oy+ty*tilePx+dy, c)
				}
			}
		}
	}

	red := Color{R: 255, G: 40, B: 40}
	px := ox + int(p.X*tilePx)
	py := oy + int(p.Y*tilePx)
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			fb.Set(px+dx, py+dy, red)
		}
	}
	for step := 2; step <= 8; step++ {
		fb.Set(
			px+int(math.Cos(p.Angle)*float64(step)),
			py+int(math.Sin(p.Angle)*float64(step)),
			red,
		)
	}
}
