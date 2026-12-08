package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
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

// Accepts the index of a character in the output.
// Returns which step (N) it is part of,
// and which character it is within that step segment.
// Step 0 is the original seed.
func StepOf(index, seedLength int) (int, int) {
	if index < seedLength {
		return 0, index
	}

	var step, i = 1, index - seedLength
	for i >= step {
		i -= step
		step++
	}

	return step, i
}

func CharacterAt(index int, seed string) byte {
	if index < len(seed) {
		return seed[index]
	}

	var step, i = StepOf(index, len(seed))
	var copyFromIndex = 2 * step - 2 - i
	return CharacterAt(copyFromIndex, seed)
}

func ComputePassword(seed string, start, length int) string {
	var password = make([]byte, length)
	for i := range length {
		var extendedIndex = start + i
		password[i] = CharacterAt(extendedIndex, seed)
	}
	return string(password)
}

const PASSWORD_OFFSET = 100_000_000_000_000

func main() {
	var seed, start, length = ParseInput(os.Stdin)
	var password = ComputePassword(seed, start + PASSWORD_OFFSET - 1, length)
	fmt.Println(password)
}
