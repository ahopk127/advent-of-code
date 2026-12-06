package main

import (
	"bufio"
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

func intSqrt(i int) int {
	var sqrt = math.Sqrt(float64(i))
	if sqrt != float64(int(sqrt)) {
		panic(fmt.Errorf("non-integer square root %v", sqrt))
	}
	return int(sqrt)
}

func assert1[T any](x T, err error) T {
	if err != nil {
		panic(err)
	} else {
		return x
	}
}

type Connections[E comparable] map[E]map[E]bool

func (c Connections[E]) AddConnection(a, b E) {
	c.addIndividualLink(a, b)
	c.addIndividualLink(b, a)
}

func (c Connections[E]) addIndividualLink(a, b E) {

	if c[a] == nil {
		c[a] = map[E]bool{b: true}
	} else {
		c[a][b] = true
	}
}

func (c Connections[E]) ConnectionsSlice(a E) []E {
	return slices.Collect(maps.Keys(c[a]))
}

func (c Connections[E]) ConnectionsWithNeighbours(a E, neighbourCount int) []E {
	var connections = make([]E, 0, len(c[a]))
	for v := range c[a] {
		if len(c[v]) == neighbourCount {
			connections = append(connections, v)
		}
	}
	return connections
}

func ParseConnections(scanner *bufio.Scanner) Connections[int] {
	var c = make(Connections[int])
	for scanner.Scan() {
		if scanner.Text() == "" {
			continue
		}

		var left, right, found = strings.Cut(scanner.Text(), "-")
		var leftInt = assert1(strconv.Atoi(left))
		if !found {
			panic(fmt.Errorf("invalid row: %q", scanner.Text()))
		}
		for rightPart := range strings.FieldsFuncSeq(right, func(r rune) bool { return r == ',' }) {
			var rightInt = assert1(strconv.Atoi(rightPart))
			c.AddConnection(leftInt, rightInt)
		}
	}

	return assert1(c, scanner.Err())
}

func EmptyGrid(sideLength int) [][]int {
	var grid = make([][]int, sideLength)
	for i := range sideLength {
		grid[i] = make([]int, sideLength)
	}
	return grid
}

func UnusedConnection(c Connections[int], grid [][]int, row, col int) int {
	for neighbourOfNeighbour := range c[grid[row-1][col]] {
		if row > 1 && grid[row-2][col] == neighbourOfNeighbour {
			continue
		} else if col > 0 && grid[row-1][col-1] == neighbourOfNeighbour {
			continue
		} else if col < len(grid[row])-1 && grid[row-1][col+1] == neighbourOfNeighbour {
			continue
		}

		return neighbourOfNeighbour
	}

	panic("should not get here")
}

func MakeGrid(c Connections[int]) [][]int {
	var topLeftCorner = -1
	for node, nodeConnections := range c {
		if len(nodeConnections) == 2 {
			// corners always have 2 connections
			topLeftCorner = node
			break
		}
	}

	if topLeftCorner == -1 {
		panic("no corner found")
	}

	var grid = EmptyGrid(intSqrt(len(c)))
	grid[0][0] = topLeftCorner
	grid[0][1] = c.ConnectionsSlice(topLeftCorner)[0]
	for i := 2; i < len(grid)-1; i++ {
	INNER:
		for _, connectedNode := range c.ConnectionsWithNeighbours(grid[0][i-1], 3) {
			if connectedNode != grid[0][i-2] {
				grid[0][i] = connectedNode
				break INNER
			}
		}
	}
	for _, node := range c.ConnectionsWithNeighbours(grid[0][len(grid)-2], 2) {
		if node != topLeftCorner {
			grid[0][len(grid)-1] = node
		}
	}

	for row := 1; row < len(grid); row++ {
		for col := 0; col < len(grid[row]); col++ {
			grid[row][col] = UnusedConnection(c, grid, row, col)
		}
	}

	return grid
}

type pair = struct{ x, y int }

var correctCoordinates = map[int]pair{1: {47, 30}, 2: {29, 59}, 3: {56, 35}}

const (
	NO_ROTATION = iota
	CLOCKWISE
	HALF_TURN
	COUNTERCLOCKWISE
)

func gridIndices[E comparable](grid [][]E, item E) pair {
	for row := range len(grid) {
		for col := range len(grid[row]) {
			if grid[row][col] == item {
				return pair{row, col}
			}
		}
	}

	panic(fmt.Errorf("item %v not found in grid", item))
}

func Coordinates(grid [][]int, item, rotation int, reflectX bool, offset pair) pair {
	var gridCoordinates = gridIndices(grid, item)
	switch rotation {
	case CLOCKWISE:
		gridCoordinates = pair{gridCoordinates.y, -gridCoordinates.x}
	case HALF_TURN:
		gridCoordinates = pair{-gridCoordinates.x, -gridCoordinates.y}
	case COUNTERCLOCKWISE:
		gridCoordinates = pair{-gridCoordinates.y, gridCoordinates.x}
	}

	if reflectX {
		gridCoordinates.x *= -1
	}

	return pair{gridCoordinates.x + offset.x, gridCoordinates.y + offset.y}
}

func TryOrientation(grid [][]int, rotation int, reflectX bool) (pair, bool) {
	var oneCoords = Coordinates(grid, 1, rotation, reflectX, pair{0, 0})
	var offset = pair{correctCoordinates[1].x - oneCoords.x, correctCoordinates[1].y - oneCoords.y}
	var twoCoords = Coordinates(grid, 2, rotation, reflectX, offset)
	var threeCoords = Coordinates(grid, 3, rotation, reflectX, offset)
	return offset, twoCoords == correctCoordinates[2] && threeCoords == correctCoordinates[3]
}

// Tries all orientations, and returns (rotation, reflectX, offset).
func TryOrientations(grid [][]int) (int, bool, pair) {
	for rotation := range 4 {
		for _, reflectX := range []bool{false, true} {
			if offset, found := TryOrientation(grid, rotation, reflectX); found {
				return rotation, reflectX, offset
			}
		}
	}

	panic("oh no")
}

func main() {
	var connections = ParseConnections(bufio.NewScanner(os.Stdin))
	var grid = MakeGrid(connections)
	var rotation, reflectX, offset = TryOrientations(grid)
	var coordinates = Coordinates(grid, 2026, rotation, reflectX, offset)
	fmt.Printf("%v,%v\n", coordinates.x, coordinates.y)
}
