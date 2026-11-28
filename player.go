package main

import "math"

// Player is the viewpoint in the world. X and Y are in tile units, so
// (2.5, 4.5) is the center of tile column 2, row 4.
type Player struct {
	X, Y  float64
	Angle float64 // radians, 0 points right, positive turns clockwise on screen
}

const (
	moveSpeed = 0.05         // tiles per tick
	turnSpeed = math.Pi / 60 // radians per tick
)

// Step applies one tick of input to the player. It is pure logic, so it can
// be tested without a window.
//
// TODO(you): stop the player from walking into walls. Check the tile you
// would move into with Map.IsWall before moving, and handle each axis
// separately so the player can slide along a wall.
func (p *Player) Step(in Input) {
	p.Angle += in.Turn * turnSpeed
	p.X += math.Cos(p.Angle) * in.Forward * moveSpeed
	p.Y += math.Sin(p.Angle) * in.Forward * moveSpeed
}
