package main

func main() {
	grid := createGrid(4, 2)
	setStarterPointOnGrid(1, 1, &grid)
	markNeighborsVisited(&grid)
	printGrid(&grid)

}
