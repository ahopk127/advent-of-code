package main

import (
	"bufio"
	"fmt"
	"io"
	"maps"
	"os"
	"regexp"
	"slices"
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
	AT      = regexp.MustCompile(`(\w+) is at (\d+),(\d+)`)
	FROM    = regexp.MustCompile(`(\w+) is ([+-]\d+),([+-]\d+) from (\w+)`)
	BETWEEN = regexp.MustCompile(`(\w+) is between (\w+) and (\w+)`)
)

type Coordinates struct{ x, y int }

func (c Coordinates) Plus(o Coordinates) Coordinates {
	return Coordinates{x: c.x + o.x, y: c.y + o.y}
}

func (c Coordinates) Minus(o Coordinates) Coordinates {
	return Coordinates{x: c.x - o.x, y: c.y - o.y}
}

func (c Coordinates) Average(o Coordinates) Coordinates {
	return Coordinates{x: (c.x + o.x)/2, y: (c.y + o.y)/2}
}

type Instruction interface{
	ComputePosition(item string, positions map[string]Coordinates) (Coordinates, bool)
	Letters() []string
}

type InstructionAt struct{ item string; coords Coordinates }

func (i InstructionAt) ComputePosition(item string, positions map[string]Coordinates) (Coordinates, bool) {
	return i.coords, item == i.item
}

func (i InstructionAt) Letters() []string { return []string{i.item} }

type InstructionFrom struct {
	start, item string
	offset Coordinates
}

func (i InstructionFrom) ComputePosition(item string, positions map[string]Coordinates) (Coordinates, bool) {
	if item == i.item {
		var position, found = positions[i.start]
		return position.Plus(i.offset), found
	} else if item == i.start {
		var position, found = positions[i.item]
		return position.Minus(i.offset), found
	}
	return Coordinates{}, false
}

func (i InstructionFrom) Letters() []string { return []string{i.item, i.start} }

type InstructionBetween struct{ item, a, b string }

func (i InstructionBetween) ComputePosition(item string, positions map[string]Coordinates) (Coordinates, bool) {
	if item == i.item {
		var coordsA, foundA = positions[i.a]
		var coordsB, foundB = positions[i.b]
		return coordsA.Average(coordsB), foundA && foundB
	} else if item == i.a {
		var coordsItem, foundItem = positions[i.item]
		var coordsB, foundB = positions[i.b]
		return coordsItem.Plus(coordsItem.Minus(coordsB)), foundItem && foundB
	} else if item == i.b {
		var coordsA, foundA = positions[i.a]
		var coordsItem, foundItem = positions[i.item]
		return coordsItem.Plus(coordsItem.Minus(coordsA)), foundItem && foundA
	}
	return Coordinates{}, false
}

func (i InstructionBetween) Letters() []string { return []string{i.item, i.a, i.b} }

func ParseInstruction(instruction string) Instruction {
	if subexps := AT.FindStringSubmatch(instruction); subexps != nil {
		return InstructionAt{item: subexps[1], coords: Coordinates{
			x: assert1(strconv.Atoi(subexps[2])), y: assert1(strconv.Atoi(subexps[3])),
		}}
	} else if subexps := FROM.FindStringSubmatch(instruction); subexps != nil {
		return InstructionFrom{item: subexps[1], start: subexps[4], offset: Coordinates{
			x: assert1(strconv.Atoi(subexps[2])), y: assert1(strconv.Atoi(subexps[3])),
		}}
	} else if subexps := BETWEEN.FindStringSubmatch(instruction); subexps != nil {
		return InstructionBetween{item: subexps[1], a: subexps[2], b: subexps[3]}
	}

	panic("invalid pattern")
}

func ParseInstructions(r io.Reader) (map[string][]Instruction, error) {
	var instructions = make(map[string][]Instruction)
	var scanner = bufio.NewScanner(r)
	for scanner.Scan() {
		if scanner.Text() == "" {
			continue
		}
		var instruction = ParseInstruction(scanner.Text())
		for _, letter := range instruction.Letters() {
			instructions[letter] = append(instructions[letter], instruction)
		}
	}

	return instructions, scanner.Err()
}

func ComputePosition(item string, instructions map[string][]Instruction) (Coordinates, bool) {
	var letters = slices.Sorted(maps.Keys(instructions))
	var positions = make(map[string]Coordinates, len(letters))
	var foundAny = true
	for foundAny {
		foundAny = false
		for _, letter := range letters {
			if _, found := positions[letter]; found {
				continue
			}
			for _, letterInstruction := range instructions[letter] {
				if coords, found := letterInstruction.ComputePosition(letter, positions); found {
					foundAny = true
					positions[letter] = coords
					fmt.Printf("%s is at %v, thanks to %#v.\n", letter, coords, letterInstruction)
				}
			}
		}

		if coords, found := positions[item]; found {
			return coords, true
		}

		fmt.Println("done round")
		fmt.Println()
	}

	return Coordinates{}, false
}

func main() {
	var instructions = assert1(ParseInstructions(os.Stdin))
	for _, letter := range slices.Sorted(maps.Keys(instructions)) {
		fmt.Println("INSTRUCTIONS FOR", letter)
		for _, part := range instructions[letter] {
			fmt.Printf("%#v\n", part)
		}
	}
	fmt.Println()
	var position, found = ComputePosition("X", instructions)
	if !found { panic("X not found") }
	fmt.Printf("%d,%d", position.x, position.y)
}
