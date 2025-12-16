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
		if len(scanner.Text()) != 0 {
			data = append(data, []byte(scanner.Text()))
		}
	}
	if scanner.Err() != nil {
		log.Fatalln(scanner.Err())
	}
	return data
}

func countPaths(data [][]byte) int {
	var paths = make([]int, len(data[0]))
	for i, char := range data[0] {
		if char == 'S' {
			paths[i] = 1
		}
	}

	for i := 1; i < len(data); i++ {
		var nextPaths = make([]int, len(data[0]))
		for j, char := range data[i] {
			if char == '^' {
				nextPaths[j-1] += paths[j]
				nextPaths[j+1] += paths[j]
			} else if char == '.' {
				nextPaths[j] += paths[j]
			}
		}
		paths = nextPaths
	}

	var totalPaths = 0
	for _, p := range paths {
		totalPaths += p
	}
	return totalPaths
}

func main() {
	fmt.Println(countPaths(parseInput(os.Stdin)))
}
