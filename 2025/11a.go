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

func ReadPaths(r io.Reader) map[string][]string {
	var paths = make(map[string][]string)
	for line := range Lines(r) {
		var split = strings.Index(line, ": ")
		var in, out = line[:split], strings.Fields(line[split+2:])
		paths[in] = out
	}
	return paths
}

func CountPaths(paths map[string][]string, start string) int {
	var pathCount = 0
	for _, next := range paths[start] {
		if next == "out" {
			pathCount++
		} else {
			pathCount += CountPaths(paths, next)
		}
	}
	return pathCount
}

func main() {
	var paths = ReadPaths(os.Stdin)
	fmt.Println(CountPaths(paths, "you"))
}
