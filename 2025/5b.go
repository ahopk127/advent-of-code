package main

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
)

type IntRange struct {
	left, right int
}

func (r IntRange) String() string {
	return fmt.Sprintf("%d-%d", r.left, r.right)
}

func ParseInput(r io.Reader) ([]IntRange, []int, error) {
	var ranges []IntRange
	var scanner = bufio.NewScanner(r)
	for scanner.Scan() && len(scanner.Text()) > 0 {
		var left, right, found = strings.Cut(scanner.Text(), "-")
		if !found {
			return nil, nil, fmt.Errorf("Invalid range %q.", scanner.Text())
		}

		var leftInt, err = strconv.Atoi(left)
		if err != nil {
			return nil, nil, fmt.Errorf("Invalid int %q: %w", left, err)
		}

		rightInt, err := strconv.Atoi(right)
		if err != nil {
			return nil, nil, fmt.Errorf("Invalid int %q: %w", right, err)
		}

		ranges = append(ranges, IntRange{leftInt, rightInt})
	}

	var ids []int
	for scanner.Scan() && len(scanner.Text()) > 0 {
		id, err := strconv.Atoi(scanner.Text())
		if err != nil {
			return nil, nil, err
		}
		ids = append(ids, id)
	}

	return ranges, ids, scanner.Err()
}

func MergeOverlapping(ranges []IntRange) []IntRange {
	slices.SortFunc(ranges, func(a, b IntRange) int {
		return cmp.Compare(a.left, b.left)
	})

	// using an explicit for loop so I do the length check every iteration;
	// the length of the slice will be changing within the loop
	for i := 0; i < len(ranges)-1; {
		if ranges[i].right >= ranges[i+1].left-1 {
			ranges[i].right = max(ranges[i].right, ranges[i+1].right)
			ranges = slices.Delete(ranges, i+1, i+2)
		} else {
			i++
		}
	}

	return ranges
}

func AnyContains(ranges []IntRange, i int) bool {
	for _, r := range ranges {
		if r.left <= i && i <= r.right {
			return true
		}
	}

	return false
}

func assert2[T1, T2 any](t1 T1, t2 T2, err error) (T1, T2) {
	if err == nil {
		return t1, t2
	} else {
		panic(err)
	}
}

func main() {
	var freshRanges, _ = assert2(ParseInput(os.Stdin))
	freshRanges = MergeOverlapping(freshRanges)

	var freshCount = 0
	for _, r := range freshRanges {
		freshCount += r.right - r.left + 1
	}
	fmt.Println(freshCount)
}
