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

func printGrid(grid Grid) {
	for _, row := range grid.Cells {
		fmt.Println(row)
	}
}

func setStarterPointOnGrid(locationRow int, locationColumn int, grid *Grid) {
	grid.Cells[locationRow][locationColumn].isStarterPoint = true
	grid.StartLocation = Coord{
		Row: locationRow,
		Col: locationColumn,
	}
}

func getStarterPointOnGrid(grid Grid) {

}
