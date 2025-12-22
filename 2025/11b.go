package main

import (
	"bufio"
	"fmt"
	"io"
	"iter"
	"os"
	"strings"
)

func Lines(r io.Reader) iter.Seq[string] {
	var scanner = bufio.NewScanner(r)
	return func(yield func(string) bool) {
		for scanner.Scan() {
			if len(scanner.Text()) == 0 {
				continue
			}
			if !yield(scanner.Text()) {
				return
			}
		}
		if scanner.Err() != nil {
			panic(scanner.Err())
		}
	}
}

func ReadSteps(r io.Reader) map[string][]string {
	var steps = make(map[string][]string)
	for line := range Lines(r) {
		var split = strings.Index(line, ": ")
		var in, out = line[:split], strings.Fields(line[split+2:])
		steps[in] = out
	}
	return steps
}

var cache = make(map[string][4]int)

func CountPaths(steps map[string][]string, start string) (int, int, int, int) {
	if start == "out" {
		return 1, 0, 0, 0
	}

	if values, found := cache[start]; found {
		return values[0], values[1], values[2], values[3]
	}

	var withNeither, withFFT, withDAC, withBoth = 0, 0, 0, 0
	for _, next := range steps[start] {
		var nextNeither, nextFFT, nextDAC, nextBoth = CountPaths(steps, next)
		withNeither += nextNeither
		withFFT += nextFFT
		withDAC += nextDAC
		withBoth += nextBoth
	}

	switch start {
	case "fft":
		withFFT += withNeither
		withNeither = 0
		withBoth += withDAC
		withDAC = 0
	case "dac":
		withDAC += withNeither
		withNeither = 0
		withBoth += withFFT
		withFFT = 0
	}

	cache[start] = [4]int{withNeither, withFFT, withDAC, withBoth}

	return withNeither, withFFT, withDAC, withBoth
}

func main() {
	var steps = ReadSteps(os.Stdin)
	var _, _, _, withBoth = CountPaths(steps, "svr")
	fmt.Println(withBoth)
}
