package main

import (
	"bufio"
	"fmt"
	"io"
	"iter"
	"log"
	"os"
	"strconv"
	"strings"
)

func Lines(r io.Reader) iter.Seq[string] {
	var scanner = bufio.NewScanner(r)
	return func(yield func(string) bool) {
		for scanner.Scan() {
			if !yield(scanner.Text()) {
				return
			}
		}
		if scanner.Err() != nil {
			log.Fatal(scanner.Err())
		}
	}
}

func Assert1[T any](t T, err error) T {
	if err != nil {
		log.Fatal(err)
	}

	return t
}

type Present [][]byte

func ParsePresent(lines []string) Present {
	var present = make([][]byte, len(lines))
	for i := range len(lines) {
		present[i] = []byte(strings.TrimSpace(lines[i]))
	}
	return present
}

type Region struct {
	Width, Height int
	NumPresents   []int
}

func ParseRegion(line string) Region {
	var sizeText, presentsText, found = strings.Cut(line, ":")
	if !found {
		log.Fatal("Invalid region - no colon")
	}

	widthText, heightText, found := strings.Cut(sizeText, "x")
	if !found {
		log.Fatal("Invalid region - no x")
	}

	var region Region
	region.Width = Assert1(strconv.Atoi(widthText))
	region.Height = Assert1(strconv.Atoi(heightText))

	for part := range strings.FieldsSeq(strings.TrimSpace(presentsText)) {
		var n = Assert1(strconv.Atoi(part))
		region.NumPresents = append(region.NumPresents, n)
	}

	return region
}

func ReadInput(r io.Reader) ([]Present, []Region) {
	var presents []Present
	var regions []Region
	var thisPresentText []string
	for line := range Lines(r) {
		if strings.Contains(line, "x") {
			regions = append(regions, ParseRegion(line))
		} else if strings.Contains(line, ":") {
			thisPresentText = nil
		} else if len(line) == 0 {
			presents = append(presents, ParsePresent(thisPresentText))
		} else {
			thisPresentText = append(thisPresentText, line)
		}
	}
	return presents, regions
}

func main() {
	var presents, regions = ReadInput(os.Stdin)
	for i := range len(presents[0]) {
		for j := range len(presents) {
			fmt.Print(string(presents[j][i]))
			fmt.Print(" ")
		}
		fmt.Println()
	}
	fmt.Println(regions)
}
