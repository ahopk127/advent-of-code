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

// X_BLOCKERS = rune (anti-X) it cannot have direction X
//            = does not have direction anti-X
// X_REQUIRED = rune (anti-X) it must have direction X
//            = has direction anti-X
var (
	HAS_UP         = []rune{VERTICAL, UP_RIGHT, UP_LEFT}
	HAS_DOWN       = []rune{VERTICAL, DOWN_RIGHT, DOWN_LEFT}
	HAS_LEFT       = []rune{HORIZONTAL, UP_LEFT, DOWN_LEFT}
	HAS_RIGHT      = []rune{HORIZONTAL, UP_RIGHT, DOWN_RIGHT}
	UP_BLOCKERS    = []rune{OBSTRUCTION, HORIZONTAL, UP_RIGHT, UP_LEFT}
	UP_REQUIRED    = HAS_DOWN
	DOWN_BLOCKERS  = []rune{OBSTRUCTION, HORIZONTAL, DOWN_RIGHT, DOWN_LEFT}
	DOWN_REQUIRED  = HAS_UP
	LEFT_BLOCKERS  = []rune{OBSTRUCTION, VERTICAL, UP_LEFT, DOWN_LEFT}
	LEFT_REQUIRED  = HAS_RIGHT
	RIGHT_BLOCKERS = []rune{OBSTRUCTION, VERTICAL, UP_RIGHT, DOWN_RIGHT}
	RIGHT_REQUIRED = HAS_LEFT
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

// Finds the trace that goes at (row, col), if there is only one possibility.
// Otherwise, returns UNKNOWN.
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

// Find all possibilities for the trace at (row, col)
func FindShapes(board [][]rune, row, col int) []rune {
	var noUp = row == 0 || slices.Contains(UP_BLOCKERS, board[row-1][col])
	var noDown = row == len(board)-1 || slices.Contains(DOWN_BLOCKERS, board[row+1][col])
	var noLeft = col == 0 || slices.Contains(LEFT_BLOCKERS, board[row][col-1])
	var noRight = col == len(board[row])-1 || slices.Contains(RIGHT_BLOCKERS, board[row][col+1])
	var mustUp = row != 0 && slices.Contains(UP_REQUIRED, board[row-1][col])
	var mustDown = row != len(board)-1 && slices.Contains(DOWN_REQUIRED, board[row+1][col])
	var mustLeft = col != 0 && slices.Contains(LEFT_REQUIRED, board[row][col-1])
	var mustRight = col != len(board[row])-1 && slices.Contains(RIGHT_REQUIRED, board[row][col+1])

	var options = []rune{HORIZONTAL, VERTICAL, UP_LEFT, UP_RIGHT, DOWN_LEFT, DOWN_RIGHT}
	if noUp {
		options = slices.DeleteFunc(options, func(r rune) bool { return slices.Contains(HAS_UP, r) })
	} else if mustUp {
		options = slices.DeleteFunc(options, func(r rune) bool { return !slices.Contains(HAS_UP, r) })
	}

	if noDown {
		options = slices.DeleteFunc(options, func(r rune) bool { return slices.Contains(HAS_DOWN, r) })
	} else if mustDown {
		options = slices.DeleteFunc(options, func(r rune) bool { return !slices.Contains(HAS_DOWN, r) })
	}

	if noLeft {
		options = slices.DeleteFunc(options, func(r rune) bool { return slices.Contains(HAS_LEFT, r) })
	} else if mustLeft {
		options = slices.DeleteFunc(options, func(r rune) bool { return !slices.Contains(HAS_LEFT, r) })
	}

	if noRight {
		options = slices.DeleteFunc(options, func(r rune) bool { return slices.Contains(HAS_RIGHT, r) })
	} else if mustRight {
		options = slices.DeleteFunc(options, func(r rune) bool { return !slices.Contains(HAS_RIGHT, r) })
	}

	return options
}

func TryUpdateSquare(board [][]rune, row, col int) bool {
	if board[row][col] != UNKNOWN {
		return false
	}

	board[row][col] = FindShape(board, row, col)
	return board[row][col] != UNKNOWN
}

func AddNeighbours(board [][]rune, neighbours *[]struct{ row, col int }, row, col int) {
	var position = struct{ row, col int }{row, col}
	if slices.Contains(*neighbours, position) {
		return
	}
	if board[row][col] != UNKNOWN {
		return
	}

	*neighbours = append(*neighbours, position)
	if row > 0 {
		AddNeighbours(board, neighbours, row-1, col)
	}
	if row < len(board)-1 {
		AddNeighbours(board, neighbours, row+1, col)
	}
	if col > 0 {
		AddNeighbours(board, neighbours, row, col-1)
	}
	if col < len(board)-1 {
		AddNeighbours(board, neighbours, row, col+1)
	}
}

// Only look at the provided item and its unknown neighbours
func TryUpdateRegion(board [][]rune, row, col int) bool {
	var neighbours []struct{ row, col int }
	AddNeighbours(board, &neighbours, row, col)

	var changed = false
	for _, n := range neighbours {
		changed = TryUpdateSquare(board, n.row, n.col) || changed
	}

	return changed
}

// Assigns a trace to every space where there is only one possibility.
func TryUpdateBoard(board [][]rune) bool {
	var changed = false

	for row := range len(board) {
		for col := range len(board[row]) {
			changed = TryUpdateSquare(board, row, col) || changed
		}
	}

	return changed
}

type Direction int

const (
	UP = Direction(iota)
	DOWN
	RIGHT
	LEFT
)

func (d Direction) String() string {
	return []string{"↑", "↓", "→", "←"}[int(d)]
}

func opposite(direction Direction) Direction {
	return direction ^ 0b01
}

func move(row, col int, direction Direction) (int, int) {
	switch direction {
	case UP:
		return row - 1, col
	case DOWN:
		return row + 1, col
	case LEFT:
		return row, col - 1
	case RIGHT:
		return row, col + 1
	}

	panic(fmt.Errorf("invalid direction %d", direction))
}

var neighbours = map[rune][]Direction{
	HORIZONTAL: {LEFT, RIGHT},
	VERTICAL:   {UP, DOWN},
	UP_RIGHT:   {UP, RIGHT},
	UP_LEFT:    {UP, LEFT},
	DOWN_RIGHT: {DOWN, RIGHT},
	DOWN_LEFT:  {DOWN, LEFT},
}

// Returns true if (row, col) could be part of a loop
func ValidLoopPart(board [][]rune, row, col int) bool {
	if row < 0 || row >= len(board) {
		return false
	} else if col < 0 || col >= len(board[col]) {
		return false
	}

	var point = board[row][col]
	return point != UNKNOWN && point != OBSTRUCTION
}

// Finds the size of the loop thot contains (startRow, startCol)
// Returns 0 if there is no loop there.
func LoopSize(board [][]rune, startRow, startCol int) int {
	var row, col, loopSize = startRow, startCol, 1
	// pick one direction to move arbitrarily
	var nextMove = neighbours[board[row][col]][0]
	row, col = move(row, col, nextMove)

	for row != startRow || col != startCol {
		if !ValidLoopPart(board, row, col) {
			return 0
		}

		var forbiddenDirection = opposite(nextMove)
		var possibleMoves = neighbours[board[row][col]]
		if possibleMoves[0] == forbiddenDirection {
			nextMove = possibleMoves[1]
		} else {
			nextMove = possibleMoves[0]
		}

		row, col = move(row, col, nextMove)
		loopSize++
	}

	return loopSize
}

// Finds the number of non-obstruction entries in the board.
func SizeMinusObstructions(board [][]rune) int {
	var size = 0
	for row := range len(board) {
		for col := range len(board[row]) {
			if board[row][col] != OBSTRUCTION {
				size++
			}
		}
	}
	return size
}

// Attempts to fill in the board by trying all posibilities.
// Entries that lead to a loop that doesn't cover the whole board are ignored.
func TryAllPossibleBoards(board [][]rune, row, col int) ([][]rune, bool) {
	if board[row][col] != UNKNOWN {
		if board[row][col] != OBSTRUCTION {
			var loopSize = LoopSize(board, row, col)
			var expectedSize = SizeMinusObstructions(board)
			if loopSize != 0 {
				return board, loopSize == expectedSize
			}
		}

		if col < len(board[row])-1 {
			return TryAllPossibleBoards(board, row, col+1)
		} else if row < len(board)-1 {
			return TryAllPossibleBoards(board, row+1, 0)
		} else {
			return nil, false
		}
	}

	var options = FindShapes(board, row, col)
	for _, shape := range options {
		var boardCopy = CloneBoard(board)
		boardCopy[row][col] = shape
		TryUpdateRegion(boardCopy, row, col)
		if board, valid := TryAllPossibleBoards(boardCopy, row, col); valid {
			return board, true
		}
	}

	return nil, false
}

var unicodeBoardCharacters = map[rune]rune{
	'-': '─', '|': '│', '.': '·', '#': '█',
	'F': '┌', 'J': '┘', '7': '┐', 'L': '└',
}

func PrintBoard(board [][]rune) {
	for row := range len(board) {
		for col := range len(board[row]) {
			fmt.Printf("%c", unicodeBoardCharacters[board[row][col]])
		}
		fmt.Println()
	}
}

func CloneBoard(board [][]rune) [][]rune {
	var clone = make([][]rune, len(board))
	for i := range len(board) {
		var row = make([]rune, len(board[i]))
		copy(row, board[i])
		clone[i] = row
	}
	return clone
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
	fmt.Println("Initial board:")
	PrintBoard(board)
	fmt.Println()
	for changed := true; changed; changed = TryUpdateBoard(board) {
	}
	fmt.Println("After part A:")
	PrintBoard(board)
	fmt.Println()
	if validBoard, found := TryAllPossibleBoards(board, 0, 0); found {
		fmt.Println("Valid board:")
		PrintBoard(validBoard)
		fmt.Println("Time to print:", PrintingTime(validBoard))
	} else {
		panic("no valid board found")
	}
}
