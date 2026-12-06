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

func bestMove(current rune, counts map[rune]int) rune {
	if counts[current] > 0 {
		return current
	}

	var pi = func(i int) int { // previous index (wrapping)
		return (i - 1 + len(pattern)) % len(pattern)
	}

	for i := pi(slices.Index(pattern, current)); pattern[i] != current; i = pi(i) {
		if counts[pattern[i]] > 0 {
			return pattern[i]
		}
	}

	panic("should not be able to reach here")
}

func total[E comparable](m map[E]int) int {
	var total = 0
	for _, v := range m {
		total += v
	}
	return total
}

func main() {
	var scanner = bufio.NewScanner(os.Stdin)
	scanner.Scan()
	var line = scanner.Text()
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	var counts = make(map[rune]int)
	for _, r := range line {
		if !slices.Contains(pattern, r) {
			continue
		}

		counts[r]++
	}

	var rearrangedDistance = 0
	var current = pattern[0]
	for total(counts) > 0 {
		var next = bestMove(current, counts)
		rearrangedDistance += distance(current, next)
		rearrangedDistance += len(pattern) * (counts[next] - 1)
		counts[next] = 0
		current = next
	}

	fmt.Println(rearrangedDistance)
}
