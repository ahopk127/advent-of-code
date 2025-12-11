package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

const MAX_AVAILABLE_NEIGHBOURS = 3

func parseRolls(r io.Reader) ([][]bool, error) {
	var s = bufio.NewScanner(r)
	var table [][]bool
	for s.Scan() {
		var row []bool
		for _, c := range s.Text() {
			row = append(row, c == '@')
		}
		if len(row) > 0 {
			table = append(table, row)
		}
	}
	return table, s.Err()
}

func neighbourRolls(table [][]bool, x, y int) int {
	var count = 0
	if y > 0 {
		if x > 0 && table[y-1][x-1] {
			count++
		}
		if table[y-1][x] {
			count++
		}
		if x < len(table[y])-1 && table[y-1][x+1] {
			count++
		}
	}
	if x > 0 && table[y][x-1] {
		count++
	}
	if x < len(table[y])-1 && table[y][x+1] {
		count++
	}
	if y < len(table)-1 {
		if x > 0 && table[y+1][x-1] {
			count++
		}
		if table[y+1][x] {
			count++
		}
		if x < len(table[y])-1 && table[y+1][x+1] {
			count++
		}
	}

	return count
}

func availableCount(table [][]bool) int {
	var count = 0
	for y := range len(table) {
		for x := range len(table[y]) {
			if !table[y][x] {
				fmt.Printf("%c", '.')
			} else if neighbourRolls(table, x, y) <= MAX_AVAILABLE_NEIGHBOURS {
				count++
				fmt.Printf("%c", 'x')
			} else {
				fmt.Printf("%c", '@')
			}
		}
		fmt.Println()
	}
	return count
}

func assert[T any](t T, err error) T {
	if err == nil {
		return t
	} else {
		panic(err)
	}
}

func main() {
	var rolls = assert(parseRolls(os.Stdin))
	fmt.Println(availableCount(rolls))
}
