package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func assert1[T any](x T, err error) T {
	if err != nil {
		panic(err)
	} else {
		return x
	}
}

func assertBool1[T any](t T, success bool) T {
	if success {
		return t
	} else {
		panic("failure")
	}
}

type Coordinates struct{ x, y int }

func (c Coordinates) Move(x, y int) Coordinates {
	return Coordinates{x: c.x + x, y: c.y + y}
}

const MAX_ROBOTS = 12

// using an array instead of a slice because it's comparable
type MultiCoordinates [MAX_ROBOTS]Coordinates

func NewMultiCoordinates(src []Coordinates) MultiCoordinates {
	if len(src) > MAX_ROBOTS {
		panic("src has too many robots!")
	}

	var dst MultiCoordinates
	copy(dst[:], src)
	return dst
}

func (mc MultiCoordinates) Move(region [][]rune, x, y int) MultiCoordinates {
	var moved MultiCoordinates
	var zero Coordinates
	for i := range MAX_ROBOTS {
		if mc[i] == zero {
			break
		}

		var newPosition = mc[i].Move(x, y)
		if region[newPosition.y][newPosition.x] == '#' {
			moved[i] = mc[i]
		} else {
			moved[i] = newPosition
		}
	}
	return moved
}

type RegionInfo struct {
	regionTiles                  [][]rune
	startPositions, endPositions []Coordinates
}

func ParseInput(r io.Reader) ([]RegionInfo, error) {
	var regions []RegionInfo
	var nextRegion RegionInfo

	var scanner = bufio.NewScanner(r)
	for row := 0; scanner.Scan(); row++ {
		var rowTiles = []rune(scanner.Text())
		if len(rowTiles) == 0 {
			regions = append(regions, nextRegion)
			nextRegion = RegionInfo{}
			row = -1
			continue
		}

		nextRegion.regionTiles = append(nextRegion.regionTiles, rowTiles)
		for col, tile := range rowTiles {
			var pos = Coordinates{col, row}
			if tile == '@' {
				nextRegion.startPositions = append(nextRegion.startPositions, pos)
			} else if tile == 'S' {
				nextRegion.endPositions = append(nextRegion.endPositions, pos)
			}
		}
	}

	if len(nextRegion.regionTiles) != 0 {
		regions = append(regions, nextRegion)
	}

	return regions, scanner.Err()
}

func tryAdd(region [][]rune, bestPaths map[MultiCoordinates]string, position MultiCoordinates, path string) bool {
	best, found := bestPaths[position]
	if !found || len(path) < len(best) {
		bestPaths[position] = path
	}

	return !found
}

func minSteps(region [][]rune, start, end MultiCoordinates) (int, bool) {
	var bestPaths = make(map[MultiCoordinates]string)
	bestPaths[start] = ""

	for {
		var changed = false
		for coords, bestPath := range bestPaths {
			changed = tryAdd(region, bestPaths, coords.Move(region, 1, 0), bestPath+"R") || changed
			changed = tryAdd(region, bestPaths, coords.Move(region, -1, 0), bestPath+"L") || changed
			changed = tryAdd(region, bestPaths, coords.Move(region, 0, 1), bestPath+"D") || changed
			changed = tryAdd(region, bestPaths, coords.Move(region, 0, -1), bestPath+"U") || changed
		}
		if !changed {
			var best, found = bestPaths[end]
			fmt.Println(best)
			return len(best), found
		}
	}
}

func main() {
	var distanceProduct = 1

	var regions = assert1(ParseInput(os.Stdin))
	for _, region := range regions {
		var start = NewMultiCoordinates(region.startPositions)
		var end = NewMultiCoordinates(region.endPositions)
		distanceProduct *= assertBool1(minSteps(region.regionTiles, start, end))
	}
	fmt.Println(distanceProduct)
}
