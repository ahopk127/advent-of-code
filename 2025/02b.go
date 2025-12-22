package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type IntRange struct {
	left, right int
}

func ParseRanges(line string) ([]IntRange, error) {
	var ranges []IntRange
	for part := range strings.SplitSeq(line, ",") {
		var left, right, found = strings.Cut(part, "-")
		if !found {
			return nil, fmt.Errorf("Invalid range %q.", part)
		}

		var leftInt, err = strconv.Atoi(left)
		if err != nil {
			return nil, fmt.Errorf("Invalid int %q: %w", left, err)
		}

		rightInt, err := strconv.Atoi(right)
		if err != nil {
			return nil, fmt.Errorf("Invalid int %q: %w", right, err)
		}

		ranges = append(ranges, IntRange{leftInt, rightInt})
	}

	return ranges, nil
}

func valid(id string) bool {
OUTER:
	for groupsize := 1; groupsize <= len(id)/2; groupsize++ {
		if len(id)%groupsize != 0 {
			continue
		}

		var group = id[:groupsize]

		for i := range len(id) / groupsize {
			var start = i * groupsize
			var end = (i + 1) * groupsize
			if id[start:end] != group {
				continue OUTER
			}
		}

		return false
	}

	return true
}

func invalidSum(start, end int) int {
	var sum = 0
	for i := start; i <= end; i++ {
		if !valid(strconv.Itoa(i)) {
			sum += i
		}
	}
	return sum
}

func main() {
	var r = bufio.NewReader(os.Stdin)
	var line, err = r.ReadString('\n')
	if err != nil {
		panic(err)
	}

	ranges, err := ParseRanges(strings.TrimSpace(line))
	if err != nil {
		panic(err)
	}

	var sum = 0
	for _, r := range ranges {
		sum += invalidSum(r.left, r.right)
	}
	fmt.Println(sum)
}
