package main

import (
	"bufio"
	"fmt"
	"iter"
	"os"
	"slices"
)

var letters = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

const MISSING = '?'

func increment(patternIndices []int, index, max int) {
	if patternIndices[index] >= max {
		patternIndices[index] = 0
		increment(patternIndices, index-1, max)
	} else {
		patternIndices[index] += 1
	}
}

func allPatterns(maxLength int) iter.Seq[[]rune] {
	return func(yield func([]rune) bool) {
		for length := 1; length <= maxLength; length++ {
			var lastPatternIndices = slices.Repeat([]int{len(letters) - 1}, length)
			for patternIndices := make([]int, length); !slices.Equal(patternIndices, lastPatternIndices); increment(patternIndices, length-1, len(letters)-1) {
				var pattern = make([]rune, length)
				for i := range length {
					pattern[i] = letters[patternIndices[i]]
				}

				if !yield(pattern) {
					return
				}
			}

			if !yield(slices.Repeat([]rune{letters[len(letters)-1]}, length)) {
				return
			}
		}
	}
}

func patternMatches(barcodes, pattern []rune) bool {
	for i := range barcodes {
		if barcodes[i] != MISSING && barcodes[i] != pattern[i%len(pattern)] {
			return false
		}
	}

	return true
}

func shortestPattern(barcodes []rune) []rune {
	for pattern := range allPatterns(len(barcodes)) {
		if patternMatches(barcodes, pattern) {
			return pattern
		}
	}

	panic("should be unreachable")
}

func main() {
	var totalInstructions = 0
	var scanner = bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		var barcodes = []rune(scanner.Text())
		if len(barcodes) == 0 {
			continue
		}
		var pattern = shortestPattern(barcodes)
		fmt.Println(string(barcodes), string(pattern))
		totalInstructions += len(pattern)
	}
	fmt.Println(totalInstructions)
}
