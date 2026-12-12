package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
)

type Room struct {
	Recursive, Mundane [][]rune
}

func ParseGrid(scanner *bufio.Scanner) [][]rune {
	var input [][]rune

	for scanner.Scan() {
		if scanner.Text() == "" {
			break
		} else {
			input = append(input, []rune(scanner.Text()))
		}
	}

	if scanner.Err() != nil {
		panic(scanner.Err())
	}
	return input
}

var ROOM_HEADER = regexp.MustCompile(`Room "(\w)":`)

func ParseInput(r io.Reader) map[rune]Room {
	var rooms = make(map[rune]Room)
	var scanner = bufio.NewScanner(r)

	for scanner.Scan() {
		var subexp = ROOM_HEADER.FindStringSubmatch(scanner.Text())
		if subexp == nil {
			panic("no match found for input line: " + scanner.Text())
		}

		var roomHeader = []rune(subexp[1])[0]
		scanner.Scan()
		var recursive = ParseGrid(scanner)
		var mundane = ParseGrid(scanner)
		rooms[roomHeader] = Room{Recursive: recursive, Mundane: mundane}
		scanner.Scan()
	}

	return rooms
}

const (
	LEFT_TO_RIGHT = iota
	LEFT_TO_UP
	LEFT_TO_DOWN
	UP_TO_RIGHT
	DOWN_TO_RIGHT
	UP_TO_DOWN
	NUM_DIRECTIONS
)

var (
	BEGINNING       = 0
	MIDDLE          = 1
	END             = 2
	LEFT            = Coordinates{BEGINNING, MIDDLE}
	RIGHT           = Coordinates{END, MIDDLE}
	UP              = Coordinates{MIDDLE, BEGINNING}
	DOWN            = Coordinates{MIDDLE, END}
	START_POSITIONS = [NUM_DIRECTIONS]Coordinates{LEFT, LEFT, LEFT, UP, DOWN, UP}
	END_POSITIONS   = [NUM_DIRECTIONS]Coordinates{RIGHT, UP, DOWN, RIGHT, RIGHT, DOWN}
)

type Coordinates struct{ x, y int }

func (c Coordinates) Move(x, y int) Coordinates {
	return Coordinates{x: c.x + x, y: c.y + y}
}

func tryAdd(region [][]rune, bestPaths map[Coordinates]int, position Coordinates, distance int) bool {
	if position.y < 0 || position.y >= len(region) || position.x < 0 || position.x >= len(region[position.y]) {
		return false
	} else if region[position.y][position.x] == '#' {
		return false
	} else if best, found := bestPaths[position]; found && best <= distance {
		return false
	}

	bestPaths[position] = distance
	return true
}

func MinSteps(region [][]rune, start, end Coordinates) (int, bool) {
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

func (room Room) FindMundaneDistances() [NUM_DIRECTIONS]int {
	var mundaneDistances [NUM_DIRECTIONS]int
	for direction := range NUM_DIRECTIONS {
		var relativeStart = START_POSITIONS[direction]
		var relativeEnd = END_POSITIONS[direction]
		var start = Coordinates{
			x: relativeStart.x * (len(room.Mundane[0]) - 1) / 2,
			y: relativeStart.y * (len(room.Mundane) - 1) / 2,
		}
		var end = Coordinates{
			x: relativeEnd.x * (len(room.Mundane[0]) - 1) / 2,
			y: relativeEnd.y * (len(room.Mundane) - 1) / 2,
		}

		var best, found = MinSteps(room.Mundane, start, end)
		if found {
			mundaneDistances[direction] = best
		} else {
			mundaneDistances[direction] = -1
		}
	}
	return mundaneDistances
}

func FindAllDistances(rooms map[rune]Room, recursionLevel int) map[rune][NUM_DIRECTIONS]int {
	var roomDistances = make(map[rune][NUM_DIRECTIONS]int, len(rooms))
	for key, room := range rooms {
		if recursionLevel == 0 {
			roomDistances[key] = room.FindMundaneDistances()
		} else {
			panic("not yet implemented")
		}
	}
	return roomDistances
}

func main() {
	var rooms = ParseInput(os.Stdin)
	for key, distances := range FindAllDistances(rooms, 0) {
		fmt.Printf("%c: %v\n", key, distances)
	}
}
