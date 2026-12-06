package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

const (
	tree  = '#'
	empty = '.'
)

func scanTrees(scanner *bufio.Scanner) ([][]bool, error) {
	var trees [][]bool
	for scanner.Scan() {
		var text = scanner.Text()
		var row = make([]bool, len(text))
		for i, r := range text {
			if r == tree {
				row[i] = true
			} else if r == empty {
				row[i] = false
			}
		}
		trees = append(trees, row)
	}

	return trees, scanner.Err()
}

func isSquare(trees [][]bool, row, col, size int) bool {
	var upleft = trees[row][col]
	var upright = trees[row][col+size]
	var downleft = trees[row+size][col]
	var downright = trees[row+size][col+size]
	return upleft && upright && downleft && downright
}

func countSquares(trees [][]bool) int {
	var squares = 0
	for row := range len(trees) - 1 {
		for col := range len(trees[row]) - 1 {
			var rowsLeft = len(trees) - row
			var colsLeft = len(trees[row]) - col
			for size := 1; size < min(rowsLeft, colsLeft); size++ {
				if isSquare(trees, row, col, size) {
					squares++
				}
			}
		}
	}
	return squares
}

func main() {
	var scanner = bufio.NewScanner(os.Stdin)
	var trees, err = scanTrees(scanner)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(countSquares(trees))
}
