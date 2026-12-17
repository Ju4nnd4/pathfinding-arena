package main

var adjacentDirections = []Coord{
	{Row: -1, Col: 0}, // arriba
	{Row: 1, Col: 0},  // abajo
	{Row: 0, Col: -1}, // izquierda
	{Row: 0, Col: 1},  // derecha
}

func markNeighborsVisited(grid *Grid) {
	markNeighborsVisitedAt(grid, grid.StartLocation)
}

func markNeighborsVisitedAt(grid *Grid, target Coord) {
	for _, offset := range adjacentDirections {
		neighborRow := target.Row + offset.Row
		neighborCol := target.Col + offset.Col

		if !isWithinBounds(grid, neighborRow, neighborCol) {
			continue
		}

		cell := &grid.Cells[neighborRow][neighborCol]

		if cell.isObstacle || cell.isVisited {
			continue
		}

		cell.isVisited = true
	}
}

func isWithinBounds(grid *Grid, row int, col int) bool {
	return row >= 0 && row < grid.Rows &&
		col >= 0 && col < grid.Cols
}
