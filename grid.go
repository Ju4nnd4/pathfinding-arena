package main

import "fmt"

type Cell struct {
	isObstacle     bool
	isVisited      bool
	isStarterPoint bool
	isFinalPoint   bool
}

type Coord struct {
	Row int
	Col int
}

type Grid struct {
	Rows          int
	Cols          int
	Cells         [][]Cell
	StartLocation Coord
}

func createGrid(rows int, cols int) Grid {
	cells := make([][]Cell, rows)
	for i := range cells {
		cells[i] = make([]Cell, cols)
	}
	return Grid{Rows: rows, Cols: cols, Cells: cells}
}

func printGrid(grid *Grid) {
	for _, row := range grid.Cells {
		for _, cell := range row {
			if cell.isVisited {
				fmt.Print(1, " ")
			} else if cell.isStarterPoint {
				fmt.Print(2, " ")
			} else {
				fmt.Print(0, " ")
			}
		}
		fmt.Println()
	}
}

func setStarterPointOnGrid(locationRow int, locationColumn int, grid *Grid) {
	grid.Cells[locationRow][locationColumn].isStarterPoint = true
	grid.StartLocation = Coord{
		Row: locationRow,
		Col: locationColumn,
	}
}
