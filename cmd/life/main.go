package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type cell struct {
	X   int
	Y   int
	age int
}

type game struct {
	cells    map[int]map[int]*cell
	running  bool
	camera   rl.Camera2D
	speed    int // how many generations per second
	timer    float32
	toPlace  []*cell
	toDelete []*cell
}

func main() {
	g := &game{
		cells: map[int]map[int]*cell{},
		camera: rl.Camera2D{
			Target:   rl.NewVector2(0, 0),
			Offset:   rl.NewVector2(0, 0),
			Rotation: 0.0,
			Zoom:     18.0,
		},
		speed: 1,
	}

	rl.InitWindow(800, 450, "Game of Life v0.0.1")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()

		rl.ClearBackground(rl.White)

		rl.BeginMode2D(g.camera)
		update(g)
		draw(g)
		rl.EndMode2D()

		rl.DrawText(fmt.Sprintf("Zoom: %0.2f", g.camera.Zoom), 10, 10, 18, rl.Blue)
		rl.DrawText(fmt.Sprintf("Speed: %d", g.speed), 10, 30, 18, rl.Blue)

		if g.running {
			rl.DrawText("running", 10, 50, 18, rl.Green)
		} else {
			rl.DrawText("paused", 10, 50, 18, rl.Red)
		}

		rl.EndDrawing()
	}
}

func update(g *game) {
	// place/delete logic
	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		mousePos := rl.GetScreenToWorld2D(rl.GetMousePosition(), g.camera)
		x := int(mousePos.X)
		y := int(mousePos.Y)
		g.placeCell(x, y)
		g.processPlacesAndDeletes()
	} else if rl.IsMouseButtonPressed(rl.MouseButtonRight) {
		mousePos := rl.GetScreenToWorld2D(rl.GetMousePosition(), g.camera)
		x := int(mousePos.X)
		y := int(mousePos.Y)
		g.removeCell(x, y)
		g.processPlacesAndDeletes()
	}

	// speed update logic
	if rl.IsKeyPressed(rl.KeyE) {
		mod := 1
		if rl.IsKeyDown(rl.KeyLeftShift) {
			mod = 5
		}
		g.speed += mod
	} else if rl.IsKeyPressed(rl.KeyQ) {
		mod := 1
		if rl.IsKeyDown(rl.KeyLeftShift) {
			mod = 5
		}
		g.speed -= mod
		if g.speed < 1 {
			g.speed = 1
		}
	}

	// zoom logic
	wheel := rl.GetMouseWheelMove()
	if wheel != 0 {
		mouseWorldPos := rl.GetScreenToWorld2D(rl.GetMousePosition(), g.camera)
		g.camera.Offset = rl.GetMousePosition()
		g.camera.Target = mouseWorldPos
		g.camera.Zoom += wheel * 0.1
		if g.camera.Zoom < 0.1 {
			g.camera.Zoom = 0.1
		}
	}

	// pause/unpause logic
	if rl.IsKeyPressed(rl.KeyP) {
		g.running = !g.running
	}

	// cell update logic if running
	g.timer += rl.GetFrameTime()

	if g.timer > 1.0/float32(g.speed) {
		g.updateCells()
		g.timer = 0
	}
}

func draw(g *game) {
	for _, row := range g.cells {
		for _, c := range row {
			// determine color
			colorIndex := c.age * 2
			hue := float32((colorIndex * 10) % 360)
			rl.DrawPixel(int32(c.X), int32(c.Y), rl.ColorFromHSV(hue, 0.8, 0.9))
		}
	}
}

func (g *game) placeCell(x, y int) {
	g.toPlace = append(g.toPlace, &cell{
		X: x,
		Y: y,
	})
}

func (g *game) removeCell(x, y int) {
	g.toDelete = append(g.toDelete, &cell{
		X: x,
		Y: y,
	})
}

func (g *game) processPlacesAndDeletes() {
	for _, c := range g.toPlace {
		if g.cellAt(c.X, c.Y) == nil {
			_, yOK := g.cells[c.Y]
			if !yOK {
				g.cells[c.Y] = map[int]*cell{}
			}
			g.cells[c.Y][c.X] = c
		}
	}

	for _, c := range g.toDelete {
		if g.cellAt(c.X, c.Y) != nil {
			delete(g.cells[c.Y], c.X)
			if len(g.cells[c.Y]) == 0 {
				delete(g.cells, c.Y)
			}
		}
	}

	g.toPlace = []*cell{}
	g.toDelete = []*cell{}
}

func (g *game) cellAt(x, y int) *cell {
	c, _ := g.cells[y][x]
	return c
}

func (g *game) updateCells() {
	if !g.running {
		return
	}

	for _, row := range g.cells {
		for _, c := range row {
			c.age += 1
			ns := g.getNeighborsOfCellAt(c.X, c.Y)

			// 2 or fewer neighbors, die
			// 2 or 3 live onto next generation
			// more than 3 dies
			if len(ns) < 2 || len(ns) > 3 {
				g.removeCell(c.X, c.Y)
			}

			// any dead cell with 3 live neighbors becomes a live cell
			deadNs := g.getDeadNeighborsOfCellAt(c.X, c.Y)
			for _, dc := range deadNs {
				dns := g.getNeighborsOfCellAt(dc.X, dc.Y)
				if len(dns) == 3 {
					g.placeCell(dc.X, dc.Y)
				}
			}
		}
	}

	g.processPlacesAndDeletes()
}

func (g *game) getDeadNeighborsOfCellAt(x, y int) []*cell {
	var cells []*cell
	for yy := y - 1; yy <= y+1; yy++ {
		for xx := x - 1; xx <= x+1; xx++ {
			if yy == y && xx == x {
				continue
			}

			_, yOK := g.cells[yy]
			if !yOK {
				g.cells[yy] = map[int]*cell{}
			}
			if g.cells[yy][xx] == nil {
				cells = append(cells, &cell{
					X: xx,
					Y: yy,
				})
			}
		}
	}
	return cells
}

func (g *game) getNeighborsOfCellAt(x, y int) []*cell {
	var cells []*cell
	for yy := y - 1; yy <= y+1; yy++ {
		for xx := x - 1; xx <= x+1; xx++ {
			if yy == y && xx == x {
				continue
			}

			_, yOK := g.cells[yy]
			if yOK {
				if g.cells[yy][xx] != nil {
					cells = append(cells, g.cells[yy][xx])
				}
			}
		}
	}
	return cells
}
