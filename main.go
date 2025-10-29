package main

import (
	"github.com/gen2brain/raylib-go/raylib"
)

type Game struct {
	Width    int
	Height   int
	State    [][]Droplet
	tileSize int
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
			g.State[y][x].Draw(x, y, g.tileSize, hasWaterAbove)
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

func canFlowDown(x, y int, state *[][]Droplet) bool {
	return y+1 < len(*state) && (*state)[y+1][x].volume < 1.0
}

func tryHorizontalFlow(x, y int, state *[][]Droplet) {
	current := &(*state)[y][x]

	hasWaterBelow := y+1 < len(*state) && (*state)[y+1][x].volume > 0.5
	if !hasWaterBelow {
		return
	}

	// flow right
	for offset := 1; offset <= 3 && x+offset < len((*state)[y]); offset++ {
		target := &(*state)[y][x+offset]
		if target.volume < current.volume {
			flowRate := (current.volume - target.volume) * 0.1 / float64(offset)
			fill(current, target, 1.0, flowRate)
		}
	}

	// flow left
	for offset := 1; offset <= 3 && x-offset >= 0; offset++ {
		target := &(*state)[y][x-offset]
		if target.volume < current.volume {
			flowRate := (current.volume - target.volume) * 0.1 / float64(offset)
			fill(current, target, 1.0, flowRate)
		}
	}
}

func tryDiagonalFlow(x, y int, state *[][]Droplet) {
	current := &(*state)[y][x]

	// diagonal right flow
	if x+1 < len((*state)[y]) && y+1 < len(*state) && (*state)[y+1][x+1].volume < 1.0 {
		fill(current, &(*state)[y+1][x+1], 1.0, 0.25)
	}

	// diagonal left flow
	if x > 0 && y+1 < len(*state) && (*state)[y+1][x-1].volume < 1.0 {
		fill(current, &(*state)[y+1][x-1], 1.0, 0.25)
	}
}

func processWaterCell(x, y int, newState *[][]Droplet) {
	fill(&(*newState)[y][x], &(*newState)[y+1][x], 1.0, 0.5)

	// handle sideflow
	// if all water flowed down, nothing to worry about
	if (*newState)[y][x].volume == 0 {
		return
	}

	// if water is still doing down don't try sideflow yet
	if canFlowDown(x, y, newState) {
		return
	}

	// nowhere to go, water should sideflow
	tryHorizontalFlow(x, y, newState)

	if (*newState)[y][x].volume > 0 {
		tryDiagonalFlow(x, y, newState)
	}
}

func (g *Game) Update() {
	newState := CreateGameState(len(g.State[0]), len(g.State), g.tileSize)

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
		Width:    width,
		Height:   height,
		tileSize: tileSize,
	}

	g.State = CreateGameState(g.Width/g.tileSize, g.Height/g.tileSize, tileSize)
	return g
}

func WaterGenerator(x, y, tileSize int, state *[][]Droplet) {
	droplet := Droplet{size: tileSize, volume: 1.0}
	(*state)[y][x] = droplet
}

func main() {
	game := NewGame(800, 400, 10)

	// init raylib window
	rl.InitWindow(int32(game.Width), int32(game.Height), "Water Simulation")
	defer rl.CloseWindow()

	frameCount := 0
	flowStartX := 100 / game.tileSize
	flowStartY := 100 / game.tileSize
	WaterGenerator(flowStartX, flowStartY, game.tileSize, &game.State)

	rl.SetTargetFPS(40)

	for !rl.WindowShouldClose() {
		frameCount++

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		// add continous water stream (every 5 frames)
		if frameCount%5 == 0 {
			WaterGenerator(flowStartX, flowStartY, game.tileSize, &game.State)
			WaterGenerator(flowStartX+1, flowStartY, game.tileSize, &game.State)
			WaterGenerator(flowStartX-1, flowStartY, game.tileSize, &game.State)
		}

		game.Draw()
		game.Update()
		rl.EndDrawing()
	}
}
