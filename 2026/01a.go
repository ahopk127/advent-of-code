package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
)

func mostCommon[E comparable](counts map[E]int, n int) []E {
	var cmp = func(a, b E) int { return -cmp.Compare(counts[a], counts[b]) }
	return slices.SortedStableFunc(maps.Keys(counts), cmp)[:n]
}

func main() {
	var ids = make(map[int]int)
	var scanner = bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		if scanner.Text() == "" {
			continue
		}

		var n, err = strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatal(err)
		}

		ids[n] += 1
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	var mostCommonIDs = mostCommon(ids, 3)
	fmt.Println(mostCommonIDs[0] * mostCommonIDs[1] * mostCommonIDs[2])
}
