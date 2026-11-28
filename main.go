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
	fb    *Framebuffer
	image *ebiten.Image
}

func newGame() *Game {
	return &Game{
		fb:    NewFramebuffer(screenW, screenH),
		image: ebiten.NewImage(screenW, screenH),
	}
}

// Update runs game logic at a fixed rate. Empty for now.
func (g *Game) Update() error {
	return nil
}

// Draw renders the frame and copies the framebuffer to the window.
func (g *Game) Draw(screen *ebiten.Image) {
	Render(g.fb)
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
