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

// Returns true if row and col are valid indices and trees[row][col]
func hasTree(trees [][]bool, row, col int) bool {
	return 0 <= row && row < len(trees) && 0 <= col && col < len(trees[row]) && trees[row][col]
}

func isValidSquare(trees [][]bool, row, col, sizeLR, sizeUD int) bool {
	return hasTree(trees, row, col) &&
		hasTree(trees, row+sizeUD, col+sizeLR) &&
		hasTree(trees, row+sizeLR, col-sizeUD) &&
		hasTree(trees, row+sizeUD+sizeLR, col+sizeLR-sizeUD)
}

func countSquares(trees [][]bool) int {
	var squares = 0
	for row := range len(trees) {
		for col := range len(trees[row]) {
			for sizeUD := -len(trees) + 1; sizeUD < len(trees); sizeUD++ {
				for sizeLR := -len(trees[row]) + 1; sizeLR < len(trees[row]); sizeLR++ {
					if sizeUD == 0 && sizeLR == 0 {
						continue
					}

					if isValidSquare(trees, row, col, sizeLR, sizeUD) {
						squares += 1
					}
				}
			}
		}
	}
	if squares%4 != 0 {
		panic("dividing by 4 may not work as I thought it would")
	}
	return squares / 4
}

func main() {
	var scanner = bufio.NewScanner(os.Stdin)
	var trees, err = scanTrees(scanner)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(countSquares(trees))
}
