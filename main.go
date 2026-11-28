package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

// Logical resolution. Ebitengine scales it up to the window, nearest-neighbor
// so pixels stay sharp, like the original low-res games.
const (
	screenW = 320
	screenH = 200
	scale   = 3
)

// Game holds the state Ebitengine calls into every frame.
type Game struct {
	fb     *Framebuffer
	image  *ebiten.Image
	player *Player
}

func newGame() *Game {
	return &Game{
		fb:     NewFramebuffer(screenW, screenH),
		image:  ebiten.NewImage(screenW, screenH),
		player: &Player{X: screenW / 2, Y: screenH / 2},
	}
}

// Update runs once per tick (60 times a second by default).
func (g *Game) Update() error {
	if quitRequested() {
		return ebiten.Termination
	}
	g.player.Step(ReadInput())
	return nil
}

// Draw renders the frame and copies the framebuffer to the window.
func (g *Game) Draw(screen *ebiten.Image) {
	Render(g.fb, g.player)
	g.image.WritePixels(g.fb.Pix)
	screen.DrawImage(g.image, nil)
}

// Layout tells Ebitengine the logical size of the game area.
func (g *Game) Layout(outsideW, outsideH int) (int, int) {
	return screenW, screenH
}

func main() {
	ebiten.SetWindowSize(screenW*scale, screenH*scale)
	ebiten.SetWindowTitle("re-build")

	if err := ebiten.RunGame(newGame()); err != nil {
		log.Fatal(err)
	}
}
