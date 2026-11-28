package main

import (
	"math"
	"testing"
)

func TestStepForwardMovesAlongAngle(t *testing.T) {
	p := &Player{X: 0, Y: 0, Angle: 0} // facing right
	p.Step(Input{Forward: 1})

	if math.Abs(p.X-moveSpeed) > 1e-9 || math.Abs(p.Y) > 1e-9 {
		t.Fatalf("after forward step at angle 0, got (%.3f, %.3f), want (%.3f, 0)", p.X, p.Y, moveSpeed)
	}
}

func TestStepBackwardMovesOpposite(t *testing.T) {
	p := &Player{X: 10, Y: 10, Angle: 0}
	p.Step(Input{Forward: -1})

	if math.Abs(p.X-(10-moveSpeed)) > 1e-9 {
		t.Fatalf("after backward step, X = %.3f, want %.3f", p.X, 10-moveSpeed)
	}
}

func TestStepTurnChangesAngleWithoutMoving(t *testing.T) {
	p := &Player{X: 5, Y: 5, Angle: 0}
	p.Step(Input{Turn: 1})

	if math.Abs(p.Angle-turnSpeed) > 1e-9 {
		t.Fatalf("Angle = %.4f, want %.4f", p.Angle, turnSpeed)
	}
	if p.X != 5 || p.Y != 5 {
		t.Fatalf("turning moved the player to (%.2f, %.2f)", p.X, p.Y)
	}
}
