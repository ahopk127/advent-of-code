package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
)

func parseInput(r io.Reader) [][]byte {
	var data [][]byte
	var scanner = bufio.NewScanner(r)
	for scanner.Scan() {
		data = append(data, []byte(scanner.Text()))
	}
	if scanner.Err() != nil {
		log.Fatalln(scanner.Err())
	}
	return data
}

func countSplits(data [][]byte) int {
	var splits = 0
	var beams = make([]bool, len(data[0]))
	for i, char := range data[0] {
		if char == 'S' {
			beams[i] = true
		}
	}

	for i := 1; i < len(data); i++ {
		var nextBeams = make([]bool, len(data[0]))
		for j, char := range data[i] {
			if !beams[j] {
				// do nothing - only work if there are beams
			} else if char == '^' {
				splits++
				nextBeams[j-1] = true
				nextBeams[j+1] = true
			} else if char == '.' {
				nextBeams[j] = true
			}
		}
		beams = nextBeams
	}

	return splits
}

func main() {
	fmt.Println(countSplits(parseInput(os.Stdin)))
}
