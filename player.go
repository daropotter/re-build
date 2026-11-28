package main

import "math"

// Player is the viewpoint in the world. For now X and Y are framebuffer
// pixels; the map and world units come later.
type Player struct {
	X, Y  float64
	Angle float64 // radians, 0 points right, positive turns clockwise on screen
}

// Input is the movement intent for one tick, each value in -1..1.
type Input struct {
	Forward float64 // +1 forward, -1 backward
	Turn    float64 // +1 turns right, -1 turns left
}

const (
	moveSpeed = 1.5          // framebuffer pixels per tick
	turnSpeed = math.Pi / 60 // radians per tick
)

// Step applies one tick of input to the player. It is pure logic, so it can
// be tested without a window.
func (p *Player) Step(in Input) {
	p.Angle += in.Turn * turnSpeed
	p.X += math.Cos(p.Angle) * in.Forward * moveSpeed
	p.Y += math.Sin(p.Angle) * in.Forward * moveSpeed
}
