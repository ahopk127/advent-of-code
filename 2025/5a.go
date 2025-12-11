package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type IntRange struct {
	left, right int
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
	var freshRanges, ingredients = assert2(ParseInput(os.Stdin))

	var fresh = 0
	for _, id := range ingredients {
		if AnyContains(freshRanges, id) {
			fresh++
		}
	}

	fmt.Println(fresh)
}
