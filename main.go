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
	world  *Map
	player *Player
	sound  *Sound
}

func newGame() (*Game, error) {
	if err := loadTextures(); err != nil {
		return nil, err
	}
	world, err := ParseMap(demoRows)
	if err != nil {
		return nil, err
	}
	sound, err := NewSound()
	if err != nil {
		return nil, err
	}
	return &Game{
		fb:     NewFramebuffer(screenW, screenH),
		image:  ebiten.NewImage(screenW, screenH),
		world:  world,
		player: &Player{X: world.SpawnX, Y: world.SpawnY},
		sound:  sound,
	}, nil
}

// Update runs once per tick (60 times a second by default).
func (g *Game) Update() error {
	if quitRequested() {
		return ebiten.Termination
	}
	g.player.Step(ReadInput(), g.world)
	if firePressed() {
		g.sound.PlayBlip()
	}
	return nil
}

// Draw renders the frame and copies the framebuffer to the window.
func (g *Game) Draw(screen *ebiten.Image) {
	Render(g.fb, g.world, g.player)
	g.image.WritePixels(g.fb.Pix)
	screen.DrawImage(g.image, nil)
	drawDebugOverlay(screen, g.player)
}

// Layout tells Ebitengine the logical size of the game area.
func (g *Game) Layout(outsideW, outsideH int) (int, int) {
	return screenW, screenH
}

func main() {
	ebiten.SetWindowSize(screenW*scale, screenH*scale)
	ebiten.SetWindowTitle("re-build")

	game, err := newGame()
	if err != nil {
		log.Fatal(err)
	}
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
