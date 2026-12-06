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
	grid[0][len(grid)-1] = c.ConnectionsWithNeighbours(grid[0][len(grid)-2], 2)[0]

	for row := 1; row < len(grid); row++ {
		for col := 0; col < len(grid[row]); col++ {
			grid[row][col] = UnusedConnection(c, grid, row, col)
		}
	}

	return grid
}

func main() {
	var connections = ParseConnections(bufio.NewScanner(os.Stdin))
	var grid = MakeGrid(connections)
	fmt.Println(grid[len(grid)/2][len(grid)/2])
}
