package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
)

func assert1[T any](x T, err error) T {
	if err != nil {
		panic(err)
	} else {
		return x
	}
}

const (
	UNKNOWN     = '.'
	OBSTRUCTION = '#'
	VERTICAL    = '|'
	HORIZONTAL  = '-'
	DOWN_RIGHT  = 'F'
	DOWN_LEFT   = '7'
	UP_RIGHT    = 'L'
	UP_LEFT     = 'J'
)

var (
	UP_BLOCKERS    = []rune{OBSTRUCTION, HORIZONTAL, UP_RIGHT, UP_LEFT}
	UP_REQUIRED    = []rune{VERTICAL, DOWN_RIGHT, DOWN_LEFT}
	DOWN_BLOCKERS  = []rune{OBSTRUCTION, HORIZONTAL, DOWN_RIGHT, DOWN_LEFT}
	DOWN_REQUIRED  = []rune{VERTICAL, UP_RIGHT, UP_LEFT}
	LEFT_BLOCKERS  = []rune{OBSTRUCTION, VERTICAL, UP_LEFT, DOWN_LEFT}
	LEFT_REQUIRED  = []rune{HORIZONTAL, UP_RIGHT, DOWN_RIGHT}
	RIGHT_BLOCKERS = []rune{OBSTRUCTION, VERTICAL, UP_RIGHT, DOWN_RIGHT}
	RIGHT_REQUIRED = []rune{HORIZONTAL, UP_LEFT, DOWN_LEFT}
)

func ParseInput(r io.Reader) ([][]rune, error) {
	var input [][]rune

	var scanner = bufio.NewScanner(r)
	for scanner.Scan() {
		if scanner.Text() != "" {
			input = append(input, []rune(scanner.Text()))
		}
	}

	return input, scanner.Err()
}

func FindShape(board [][]rune, row, col int) rune {
	var noUp = row == 0 || slices.Contains(UP_BLOCKERS, board[row-1][col])
	var noDown = row == len(board)-1 || slices.Contains(DOWN_BLOCKERS, board[row+1][col])
	var noLeft = col == 0 || slices.Contains(LEFT_BLOCKERS, board[row][col-1])
	var noRight = col == len(board[row])-1 || slices.Contains(RIGHT_BLOCKERS, board[row][col+1])
	var mustUp = row != 0 && slices.Contains(UP_REQUIRED, board[row-1][col])
	var mustDown = row != len(board)-1 && slices.Contains(DOWN_REQUIRED, board[row+1][col])
	var mustLeft = col != 0 && slices.Contains(LEFT_REQUIRED, board[row][col-1])
	var mustRight = col != len(board[row])-1 && slices.Contains(RIGHT_REQUIRED, board[row][col+1])

	switch {
	case noUp && noDown || mustLeft && mustRight:
		return HORIZONTAL
	case noLeft && noRight || mustUp && mustDown:
		return VERTICAL
	case noUp && noLeft || mustDown && mustRight:
		return DOWN_RIGHT
	case noUp && noRight || mustDown && mustLeft:
		return DOWN_LEFT
	case noDown && noLeft || mustUp && mustRight:
		return UP_RIGHT
	case noDown && noRight || mustUp && mustLeft:
		return UP_LEFT
	default:
		return UNKNOWN
	}
}

func TryUpdateBoard(board [][]rune) bool {
	var changed = false

	for row := range len(board) {
		for col := range len(board[row]) {
			if board[row][col] != UNKNOWN {
				continue
			}

			board[row][col] = FindShape(board, row, col)
			if board[row][col] != UNKNOWN {
				changed = true
			}
		}
	}

	return changed
}

func PrintBoard(board [][]rune) {
	for _, row := range board {
		fmt.Printf("%s\n", string(row))
	}
}

var basicPrintingTimes = map[rune]int{
	UNKNOWN: 0, OBSTRUCTION: 0,
	VERTICAL: 2, HORIZONTAL: 3, DOWN_RIGHT: 5, DOWN_LEFT: 7, UP_RIGHT: 11, UP_LEFT: 13,
}

func PrintingTime(board [][]rune) int {
	var total = 0
	for row := range len(board) {
		for col := range len(board[row]) {
			var baseTime = basicPrintingTimes[board[row][col]]
			var positionFactor = 1 + row + 1000*col
			total += baseTime * positionFactor
		}
	}
	return total
}

func main() {
	var board = assert1(ParseInput(os.Stdin))
	for changed := true; changed; changed = TryUpdateBoard(board) {
	}
	fmt.Println(PrintingTime(board))
}
