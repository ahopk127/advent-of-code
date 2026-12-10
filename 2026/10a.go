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

func tryAdd(region [][]rune, bestPaths map[Coordinates]int, position Coordinates, distance int) bool {
	if region[position.y][position.x] == '#' {
		return false
	} else if best, found := bestPaths[position]; found && best <= distance {
		return false
	}

	bestPaths[position] = distance
	return true
}

func minSteps(region [][]rune, start, end Coordinates) (int, bool) {
	var bestPaths = make(map[Coordinates]int)
	bestPaths[start] = 0

	for _, found := bestPaths[end]; !found; _, found = bestPaths[end] {
		var changed = false
		for coords, bestDistance := range bestPaths {
			changed = tryAdd(region, bestPaths, coords.Move(1, 0), bestDistance+1) || changed
			changed = tryAdd(region, bestPaths, coords.Move(-1, 0), bestDistance+1) || changed
			changed = tryAdd(region, bestPaths, coords.Move(0, 1), bestDistance+1) || changed
			changed = tryAdd(region, bestPaths, coords.Move(0, -1), bestDistance+1) || changed
		}
		if !changed {
			return 0, false
		}
	}

	return bestPaths[end], true
}

func main() {
	var distanceProduct = 1

	var regions = assert1(ParseInput(os.Stdin))
	for _, region := range regions {
		var distanceSum = 0

		for i := range len(region.startPositions) {
			var start = region.startPositions[i]
			var end = region.endPositions[i]
			distanceSum += assertBool1(minSteps(region.regionTiles, start, end))
		}
		distanceProduct *= distanceSum
	}
	fmt.Println(distanceProduct)
}
