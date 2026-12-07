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
	AT      = regexp.MustCompile(`(\w+) is at (\d+),(\d+)`)
	FROM    = regexp.MustCompile(`(\w+) is ([+-]\d+),([+-]\d+) from (\w+)`)
	BETWEEN = regexp.MustCompile(`(\w+) is between (\w+) and (\w+)`)
)

type Coordinates struct{ x, y int }

func (c Coordinates) Plus(o Coordinates) Coordinates {
	return Coordinates{x: c.x + o.x, y: c.y + o.y}
}

func (c Coordinates) Average(o Coordinates) Coordinates {
	return Coordinates{x: (c.x + o.x)/2, y: (c.y + o.y)/2}
}

type Instruction interface{
	ComputeMyPosition(instructions map[string]Instruction, positions map[string]Coordinates) Coordinates
}

type InstructionAt struct{ coords Coordinates }

func (i InstructionAt) ComputeMyPosition(instructions map[string]Instruction, positions map[string]Coordinates) Coordinates {
	return i.coords
}

type InstructionFrom struct {
	start  string
	offset Coordinates
}

func (i InstructionFrom) ComputeMyPosition(instructions map[string]Instruction, positions map[string]Coordinates) Coordinates {
	return i.offset.Plus(GetOrComputePosition(i.start, instructions, positions))
}

type InstructionBetween struct{ a, b string }

func (i InstructionBetween) ComputeMyPosition(instructions map[string]Instruction, positions map[string]Coordinates) Coordinates {
	var coordsA = GetOrComputePosition(i.a, instructions, positions)
	var coordsB = GetOrComputePosition(i.b, instructions, positions)
	return coordsA.Average(coordsB)
}

func ParseInstruction(instruction string) (string, Instruction) {
	if subexps := AT.FindStringSubmatch(instruction); subexps != nil {
		return subexps[1], InstructionAt{Coordinates{
			x: assert1(strconv.Atoi(subexps[2])), y: assert1(strconv.Atoi(subexps[3])),
		}}
	} else if subexps := FROM.FindStringSubmatch(instruction); subexps != nil {
		return subexps[1], InstructionFrom{subexps[4], Coordinates{
			x: assert1(strconv.Atoi(subexps[2])), y: assert1(strconv.Atoi(subexps[3])),
		}}
	} else if subexps := BETWEEN.FindStringSubmatch(instruction); subexps != nil {
		return subexps[1], InstructionBetween{subexps[2], subexps[3]}
	}

	panic("invalid pattern")
}

func ParseInstructions(r io.Reader) (map[string]Instruction, error) {
	var instructions = make(map[string]Instruction)
	var scanner = bufio.NewScanner(r)
	for scanner.Scan() {
		if scanner.Text() == "" {
			continue
		}
		var letter, instruction = ParseInstruction(scanner.Text())
		instructions[letter] = instruction
	}

	return instructions, scanner.Err()
}

func GetOrComputePosition(item string, instructions map[string]Instruction, positions map[string]Coordinates) Coordinates {
	if coords, found := positions[item]; found {
		return coords
	}

	var coords = instructions[item].ComputeMyPosition(instructions, positions)
	positions[item] = coords
	return coords
}

func main() {
	var instructions = assert1(ParseInstructions(os.Stdin))
	var position = GetOrComputePosition("SHOVEL", instructions, make(map[string]Coordinates))
	fmt.Printf("%d,%d", position.x, position.y)
}
