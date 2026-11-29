package main

import "math"

// wh = wall height, in pixels.
const wh = 120
const fov = math.Pi / 3

// Placeholder rendering. Nothing here is the real engine yet: it only proves
// that the framebuffer reaches the screen. The real pieces are marked TODO.

// Render draws one frame into fb.
func Render(fb *Framebuffer, m *Map, p *Player) {
	drawSky(fb)
	// drawFloor(fb, p)
	drawFloorAntialiased2(fb, p)
	// drawWalls(fb, m, p)
	drawWallsAntialiased2(fb, m, p)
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

func columnAngle(x, w int, p *Player) float64 {
	return p.Angle + math.Atan((float64(x)-float64(w)/2)/(float64(w)/2)*math.Tan(fov/2))
}

func drawFloor(fb *Framebuffer, p *Player) {
	for x := 0; x < fb.W; x++ {
		angle := columnAngle(x, fb.W, p)
		for y := fb.H/2 + 1; y < fb.H; y++ {
			d := float64(wh) / 2. / (float64(y) - float64(fb.H)/2.)
			hitX := p.X + d/math.Cos(angle-p.Angle)*math.Cos(angle)
			hitY := p.Y + d/math.Cos(angle-p.Angle)*math.Sin(angle)
			fracX := (hitX - math.Floor(hitX))
			fracY := (hitY - math.Floor(hitY))

			// One screen row is about d*d/(wh/2) world units deep here. Pick
			// the mip level where one texel is about one pixel, so distant
			// floor is averaged instead of sampled at random.
			footprint := d * d / (float64(wh) / 2)
			level := 0
			for level+1 < len(FloorMips) && float64(int(1)<<(level+1)) <= float64(FloorTexture.W)*footprint {
				level++
			}
			tex := FloorMips[level]
			texU := int(fracX*float64(tex.W)) % tex.W
			texV := int(fracY*float64(tex.H)) % tex.H
			px := tex.Get(texU, texV)
			fb.Set(x, y, Color{
				R: uint8(math.Max(0, math.Min(255, float64(px.R)/d))),
				G: uint8(math.Max(0, math.Min(255, float64(px.G)/d))),
				B: uint8(math.Max(0, math.Min(255, float64(px.B)/d))),
			})
		}
	}
}

func drawFloorAntialiased2(fb *Framebuffer, p *Player) {
	repeats := 1.0
	for x := 0; x < fb.W; x++ {
		angle := columnAngle(x, fb.W, p)
		for y := fb.H/2 + 1; y < fb.H; y++ {
			d1 := float64(wh) / 2. / (float64(y) - float64(fb.H)/2.)
			d2 := float64(wh) / 2. / (float64(y) + 0.5 - float64(fb.H)/2.)
			hitX1 := p.X + d1/math.Cos(angle-p.Angle)*math.Cos(angle)
			hitX2 := p.X + d2/math.Cos(angle-p.Angle)*math.Cos(angle)
			hitY1 := p.Y + d1/math.Cos(angle-p.Angle)*math.Sin(angle)
			hitY2 := p.Y + d2/math.Cos(angle-p.Angle)*math.Sin(angle)
			fracX1 := (hitX1 - math.Floor(hitX1))
			fracX2 := (hitX2 - math.Floor(hitX2))
			fracY1 := (hitY1 - math.Floor(hitY1))
			fracY2 := (hitY2 - math.Floor(hitY2))
			texU1 := int(fracX1*repeats*float64(FloorTexture.W)) % FloorTexture.W
			texU2 := int(fracX2*repeats*float64(FloorTexture.W)) % FloorTexture.W
			texV1 := int(fracY1*repeats*float64(FloorTexture.H)) % FloorTexture.H
			texV2 := int(fracY2*repeats*float64(FloorTexture.H)) % FloorTexture.H
			px1 := FloorTexture.GetPixel(texU1, texV1)
			px2 := FloorTexture.GetPixel(texU2, texV2)
			fb.Set(x, y, Color{
				R: uint8(math.Max(0, math.Min(255, float64((float64(px1.R)+float64(px2.R))/2./d1)))),
				G: uint8(math.Max(0, math.Min(255, float64((float64(px1.G)+float64(px2.G))/2./d1)))),
				B: uint8(math.Max(0, math.Min(255, float64((float64(px1.B)+float64(px2.B))/2./d1)))),
			})
		}
	}
}

func drawWalls(fb *Framebuffer, m *Map, p *Player) {
	for x := 0; x < fb.W; x++ {
		angle := columnAngle(x, fb.W, p)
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
		wallHeight := float64(wh) / rayLength
		for y := 0; y < int(wallHeight); y++ {
			// One texture repeat up the wall: texY spans the full height.
			texY := y * WallTexture.H / int(wallHeight)
			px := col[texY]
			fb.Set(x, fb.H/2+y-int(wallHeight/2), Color{
				R: uint8(math.Max(0, math.Min(255, float64(px.R)*wallHeight/wh))),
				G: uint8(math.Max(0, math.Min(255, float64(px.G)*wallHeight/wh))),
				B: uint8(math.Max(0, math.Min(255, float64(px.B)*wallHeight/wh))),
			})
		}
	}
}

func drawWallsAntialiased2(fb *Framebuffer, m *Map, p *Player) {
	for x := 0; x < fb.W; x++ {
		angle := columnAngle(x, fb.W, p)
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
		wallHeight := float64(wh) / rayLength
		for y := 0; y < int(wallHeight); y++ {
			// One texture repeat up the wall: texY spans the full height.
			texY1 := y * WallTexture.H / int(wallHeight)
			texY2 := int((float64(y) + 0.5) * float64(WallTexture.H) / wallHeight)
			px1 := col[texY1]
			px2 := col[texY2]
			fb.Set(x, fb.H/2+y-int(wallHeight/2), Color{
				R: uint8(math.Max(0, math.Min(255, float64((float64(px1.R)+float64(px2.R))/2.*wallHeight/wh)))),
				G: uint8(math.Max(0, math.Min(255, float64((float64(px1.G)+float64(px2.G))/2.*wallHeight/wh)))),
				B: uint8(math.Max(0, math.Min(255, float64((float64(px1.B)+float64(px2.B))/2.*wallHeight/wh)))),
			})
		}
	}
}
