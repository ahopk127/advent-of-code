package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func assert1[T any](x T, err error) T {
	if err != nil {
		panic(err)
	} else {
		return x
	}
}

var (
	INPUT = regexp.MustCompile(`Seed: (\w+)
Password start: (\d+)
Password length: (\d+)`)
)

func ParseInput(r io.Reader) (seed string, start, length int) {
	var scanner, text = bufio.NewScanner(r), ""
	scanner.Scan()
	text += scanner.Text()
	text += "\n"
	scanner.Scan()
	text += scanner.Text()
	text += "\n"
	scanner.Scan()
	text += scanner.Text()
	var subexps = INPUT.FindStringSubmatch(text)
	if subexps == nil || scanner.Err() != nil {
		panic("input parsing error")
	}

	seed = subexps[1]
	start = assert1(strconv.Atoi(subexps[2]))
	length = assert1(strconv.Atoi(subexps[3]))
	return
}

func ExtendSeed(seed string, minLength int) string {
	var extended = seed
	for step := 1; len(extended) < minLength; step++ {
		var extension strings.Builder
		for char := 2 * step - 1; char >= step; char-- {
			extension.WriteByte(extended[char - 1])
		}
		extended += extension.String()
	}
	return extended
}

func main() {
	var seed, start, length = ParseInput(os.Stdin)
	var extended = ExtendSeed(seed, start + length)
	fmt.Println(extended[start - 1 : start - 1 + length])
}
