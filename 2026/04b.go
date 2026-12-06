package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

const MISSING = '?'

func makePattern(barcodes []rune, length int) ([]rune, bool) {
	var pattern = make([]rune, length)
	for i := range len(pattern) {
		pattern[i] = MISSING
	}

	for i, r := range barcodes {
		var patternIndex = i % len(pattern)
		if r == MISSING {
			continue
		} else if pattern[patternIndex] == MISSING {
			pattern[patternIndex] = r
		} else if pattern[patternIndex] != r {
			return nil, false
		}
	}

	return pattern, true
}

func shortestPattern(barcodes []rune) []rune {
	for length := 1; length <= len(barcodes); length++ {
		if pattern, found := makePattern(barcodes, length); found {
			return pattern
		}
	}

	panic("should not be reachable")
}

func main() {
	var barcodes []rune = nil
	var scanner = bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		barcodes = slices.Concat(barcodes, []rune(scanner.Text()))
	}

	var pattern = shortestPattern(barcodes)
	fmt.Println(len(pattern))
}
