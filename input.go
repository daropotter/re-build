package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Input is the movement intent for one tick, each value in -1..1.
// It is plain data, so Player.Step can use it without knowing about the keyboard.
type Input struct {
	Forward float64 // +1 forward, -1 backward
	Turn    float64 // +1 turns right, -1 turns left
	Strafe  float64 // +1 strafe right, -1 strafe left
}

// ReadInput translates the keyboard into movement intent. Arrow keys and
// WASD both work.
func ReadInput() Input {
	var in Input
	if ebiten.IsKeyPressed(ebiten.KeyUp) || ebiten.IsKeyPressed(ebiten.KeyW) {
		in.Forward++
	}
	if ebiten.IsKeyPressed(ebiten.KeyDown) || ebiten.IsKeyPressed(ebiten.KeyS) {
		in.Forward--
	}
	if ebiten.IsKeyPressed(ebiten.KeyRight) || ebiten.IsKeyPressed(ebiten.KeyD) {
		in.Turn++
	}
	if ebiten.IsKeyPressed(ebiten.KeyLeft) || ebiten.IsKeyPressed(ebiten.KeyA) {
		in.Turn--
	}
	if ebiten.IsKeyPressed(ebiten.KeyE) {
		in.Strafe++
	}
	if ebiten.IsKeyPressed(ebiten.KeyQ) {
		in.Strafe--
	}
	return in
}

// firePressed reports whether Space was pressed in this tick only, so holding
// the key does not retrigger the sound every frame.
func firePressed() bool {
	return inpututil.IsKeyJustPressed(ebiten.KeySpace)
}

// quitRequested reports whether the player asked to close the game.
func quitRequested() bool {
	return ebiten.IsKeyPressed(ebiten.KeyEscape)
}
