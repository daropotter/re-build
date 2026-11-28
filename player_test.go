package main

import (
	"math"
	"testing"
)

// collisionRows is a 3x2 room with walls on the right side (column 4).
var collisionRows = []string{
	"#####",
	"#P..#",
	"#...#",
	"#####",
}

func mustParse(t *testing.T, rows []string) *Map {
	t.Helper()
	m, err := ParseMap(rows)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestStepForwardMovesAlongAngle(t *testing.T) {
	m := mustParse(t, collisionRows)
	p := &Player{X: 1.5, Y: 1.5, Angle: 0} // facing right
	p.Step(Input{Forward: 1}, m)

	if math.Abs(p.X-(1.5+moveSpeed)) > 1e-9 || math.Abs(p.Y-1.5) > 1e-9 {
		t.Fatalf("after forward step, got (%.3f, %.3f), want (%.3f, 1.5)", p.X, p.Y, 1.5+moveSpeed)
	}
}

func TestStepBackwardMovesOpposite(t *testing.T) {
	m := mustParse(t, collisionRows)
	p := &Player{X: 2.5, Y: 1.5, Angle: 0}
	p.Step(Input{Forward: -1}, m)

	if math.Abs(p.X-(2.5-moveSpeed)) > 1e-9 {
		t.Fatalf("after backward step, X = %.3f, want %.3f", p.X, 2.5-moveSpeed)
	}
}

func TestStepTurnChangesAngleWithoutMoving(t *testing.T) {
	m := mustParse(t, collisionRows)
	p := &Player{X: 1.5, Y: 1.5, Angle: 0}
	p.Step(Input{Turn: 1}, m)

	if math.Abs(p.Angle-turnSpeed) > 1e-9 {
		t.Fatalf("Angle = %.4f, want %.4f", p.Angle, turnSpeed)
	}
	if p.X != 1.5 || p.Y != 1.5 {
		t.Fatalf("turning moved the player to (%.2f, %.2f)", p.X, p.Y)
	}
}

func TestStepStopsAtWall(t *testing.T) {
	m := mustParse(t, collisionRows)
	p := &Player{X: 3.97, Y: 1.5, Angle: 0} // next step would enter the wall at x=4
	p.Step(Input{Forward: 1}, m)

	if p.X != 3.97 {
		t.Fatalf("player walked into the wall: X = %.3f, want 3.970", p.X)
	}
}

func TestStepSlidesAlongWall(t *testing.T) {
	m := mustParse(t, collisionRows)
	// Moving diagonally down-right into the wall: X is blocked, Y is free.
	p := &Player{X: 3.97, Y: 1.5, Angle: math.Pi / 4}
	p.Step(Input{Forward: 1}, m)

	if p.X != 3.97 {
		t.Fatalf("X changed into the wall: %.3f", p.X)
	}
	if p.Y <= 1.5 {
		t.Fatalf("player did not slide along the wall: Y = %.3f", p.Y)
	}
}
