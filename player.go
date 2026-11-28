package main

import "math"

// Player is the viewpoint in the world. X and Y are in tile units, so
// (2.5, 4.5) is the center of tile column 2, row 4.
type Player struct {
	X, Y  float64
	Angle float64 // radians, 0 points right, positive turns clockwise on screen
}

const (
	moveSpeed = 0.02          // tiles per tick
	turnSpeed = math.Pi / 180 // radians per tick
)

// Step applies one tick of input to the player. It is pure logic, so it can
// be tested without a window.
//
// TODO(you): stop the player from walking into walls. Check the tile you
// would move into with Map.IsWall before moving, and handle each axis
// separately so the player can slide along a wall.
func (p *Player) Step(in Input, world *Map) {
	p.Angle += in.Turn * turnSpeed
	xp := p.X
	p.X += math.Cos(p.Angle) * in.Forward * moveSpeed
	p.X += -math.Sin(p.Angle) * in.Strafe * moveSpeed
	if world.IsWall(int(p.X), int(p.Y)) {
		p.X = xp
	}
	yp := p.Y
	p.Y += math.Sin(p.Angle) * in.Forward * moveSpeed
	p.Y += math.Cos(p.Angle) * in.Strafe * moveSpeed
	if world.IsWall(int(p.X), int(p.Y)) {
		p.Y = yp
	}
}
