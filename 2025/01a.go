package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func parseRotation(rotation string) (int, error) {
	var magnitude, err = strconv.Atoi(strings.TrimSpace(rotation[1:]))
	if err != nil {
		return 0, fmt.Errorf("Could not parse rotation magnitude: %w", err)
	}

	if rotation[0] == 'L' {
		return -magnitude, nil
	} else if rotation[0] == 'R' {
		return magnitude, nil
	} else {
		return 0, fmt.Errorf("Invalid direction %q.", rotation[0])
	}
}

func main() {
	var zeroes, position = 0, 50
	var scanner = bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		if scanner.Text() == "" {
			continue
		}

		var change, err = parseRotation(scanner.Text())
		if err != nil {
			panic(err)
		}

		position = (position + change + 100) % 100

		if position == 0 {
			zeroes += 1
		}
	}

	fmt.Println(zeroes)
}
