package main

var adjacentDirections = []Coord{
	{Row: -1, Col: -1}, {Row: -1, Col: 0}, {Row: -1, Col: 1},
	{Row: 0, Col: -1}, {Row: 0, Col: 1},
	{Row: 1, Col: -1}, {Row: 1, Col: 0}, {Row: 1, Col: 1},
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

func isWithinBounds(grid *Grid, row, col int) bool {
	return row >= 0 && row < grid.Rows &&
		col >= 0 && col < grid.Cols
}
