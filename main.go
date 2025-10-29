package main

import (
	"github.com/gen2brain/raylib-go/raylib"
)

type Game struct {
	Width     int
	Height    int
	State     [][]Droplet
	titalSize int
}

type Droplet struct {
	volume float64 // volue the cell contains 0.0 - 1.0
	size   int
}

func (d *Droplet) Draw(x, y, tileSize int, hasWaterAbove bool) {
	pixelX := x * tileSize
	pixelY := y * tileSize

	if d.volume > 0 {
		// calculate visual height
		// full volume  == full height, half volume == half height
		height := float64(tileSize) * d.volume

		offSetY := tileSize - int(height)

		if hasWaterAbove {
			offSetY = 0
		}

		// draw the blue water rectangle
		rl.DrawRectangle(int32(pixelX), int32(pixelY+offSetY), int32(tileSize), int32(tileSize), rl.Blue)
	}
}

func (g *Game) Draw() {
	for y := range g.State {
		for x := 0; x < len(g.State[y]); x++ {

			hasWaterAbove := y > 0 && g.State[y-1][x].volume > 0
			g.State[y][x].Draw(x, y, g.titalSize, hasWaterAbove)
		}
	}
}

func reminder(droplet Droplet, maxVolume float64) float64 {
	return maxVolume - droplet.volume
}

func fill(current, target *Droplet, maxVolume, flowRate float64) {
	// how much water can be transferred
	transfer := reminder(*target, maxVolume)

	if transfer > flowRate {
		transfer = flowRate
	}

	// move water from source to dest
	current.volume -= transfer
	target.volume += transfer
}

func processWaterCell(x, y int, newState *[][]Droplet) {
	fill(&(*newState)[y][x], &(*newState)[y+1][x], 1.0, 0.5)
}

func (g *Game) Update() {
	newState := CreateGameState(len(g.State[0]), len(g.State), g.titalSize)

	// copy current state to new state
	for y := range g.State {
		copy(newState[y], g.State[y])
	}

	// process from bottom upward
	for y := len(g.State) - 1; y >= 0; y-- {
		for x := range g.State[y] {
			// only process cells with water
			if g.State[y][x].volume == 0 {
				continue
			}

			if y+1 < len(g.State) {
				processWaterCell(x, y, &newState)
			}
		}
	}

	g.State = newState
}

func CreateGameState(newWidth, newHeight, tileSize int) [][]Droplet {
	newState := make([][]Droplet, newHeight)

	for y := range newHeight {
		newState[y] = make([]Droplet, newWidth)

		for x := range newState[y] {
			newState[y][x] = Droplet{
				size: tileSize,
			}
		}
	}

	return newState
}

func NewGame(width, height, tileSize int) *Game {
	g := &Game{
		Width:     width,
		Height:    height,
		titalSize: tileSize,
	}

	g.State = CreateGameState(g.Width/g.titalSize, g.Height/g.titalSize, tileSize)
	return g
}

func main() {
	game := NewGame(800, 400, 10)

	// init raylib window
	rl.InitWindow(int32(game.Width), int32(game.Height), "Water Simulation")
	defer rl.CloseWindow()

	droplet := Droplet{size: game.titalSize, volume: 1.0}
	game.State[100/game.titalSize][400/game.titalSize] = droplet

	rl.SetTargetFPS(20)

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		game.Draw()
		game.Update()
		rl.EndDrawing()
	}
}
