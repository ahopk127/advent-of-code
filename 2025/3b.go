package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const NUM_LENGTH = 12

func largestNumber(line string, digits int) string {
	if digits <= 0 {
		return ""
	}

	var largestChar byte = 0
	var largestIndex = 0

	for i := range len(line) - (digits - 1) {
		if line[i] > largestChar {
			largestChar = line[i]
			largestIndex = i
		}
	}

	return string(largestChar) + largestNumber(line[largestIndex+1:], digits-1)
}

func assert1[T any](t T, err error) T {
	if err != nil {
		panic(err)
	} else {
		return t
	}
}

func main() {
	var sum = 0
	var scanner = bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		var line = strings.TrimSpace(scanner.Text())
		if len(line) == 0 {
			continue
		}

		var joltageStr = largestNumber(line, NUM_LENGTH)
		var joltage = assert1(strconv.Atoi(joltageStr))
		sum += joltage
	}

	fmt.Println(sum)
}
