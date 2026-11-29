package main

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

// debugCharW is the approximate width of one character of Ebitengine's debug
// font, used to right-align the overlay.
const debugCharW = 6

// drawDebugOverlay prints the player's state in the top-right corner of the
// screen. It draws on the window image, not the framebuffer, so it stays
// readable on top of the game view.
func drawDebugOverlay(screen *ebiten.Image, p *Player) {
	deg := math.Mod(p.Angle*180/math.Pi, 360)
	if deg < 0 {
		deg += 360
	}
	lines := []string{
		fmt.Sprintf("x:     %.2f", p.X),
		fmt.Sprintf("y:     %.2f", p.Y),
		fmt.Sprintf("angle: %.2f rad", p.Angle),
		fmt.Sprintf("       %.1f deg", deg),
		fmt.Sprintf("tile:  (%d, %d)", int(p.X), int(p.Y)),
	}

	width := 0
	for _, l := range lines {
		if len(l) > width {
			width = len(l)
		}
	}
	x := screenW - width*debugCharW - 4
	for i, l := range lines {
		ebitenutil.DebugPrintAt(screen, l, x, 4+i*16)
	}
}
