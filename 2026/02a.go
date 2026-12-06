package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
)

var pattern = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func distance(current, next rune) int {
	var currentPosition = slices.Index(pattern, current)
	var nextPosition = slices.Index(pattern, next)
	if currentPosition < nextPosition {
		return nextPosition - currentPosition
	} else if currentPosition > nextPosition {
		return len(pattern) + nextPosition - currentPosition
	} else {
		return len(pattern)
	}
}

func main() {
	var scanner = bufio.NewScanner(os.Stdin)
	scanner.Scan()
	var line = scanner.Text()
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	var current = pattern[0]
	var totalDistance = 0
	for _, r := range line {
		if !slices.Contains(pattern, r) {
			continue
		}

		totalDistance += distance(current, r)
		current = r
	}

	fmt.Println(totalDistance)
}
