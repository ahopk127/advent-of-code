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

const ENABLE_LOG = true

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

func (c Coordinates) String() string {
	return fmt.Sprintf("%d,%d", c.x, c.y)
}

type Instruction interface{
	ComputePosition(item string, rd *RecursionData) (Coordinates, bool)
	Letters() []string
}

type InstructionAt struct{ item string; coords Coordinates }

func (i InstructionAt) ComputePosition(item string, rd *RecursionData) (Coordinates, bool) {
	return i.coords, item == i.item
}

func (i InstructionAt) Letters() []string { return []string{i.item} }

func (i InstructionAt) String() string {
	return fmt.Sprintf("(%s = %v)", i.item, i.coords)
}

type InstructionFrom struct {
	start, item string
	offset Coordinates
}

func (i InstructionFrom) ComputePosition(item string, rd *RecursionData) (Coordinates, bool) {
	if item == i.item {
		var position, found = rd.ComputePosition(i.start)
		return position.Plus(i.offset), found
	} else if item == i.start {
		var position, found = rd.ComputePosition(i.item)
		return position.Minus(i.offset), found
	}
	return Coordinates{}, false
}

func (i InstructionFrom) Letters() []string { return []string{i.item, i.start} }

func (i InstructionFrom) String() string {
	return fmt.Sprintf("(%s = %s + %v)", i.item, i.start, i.offset)
}

type InstructionBetween struct{ item, a, b string }

func (i InstructionBetween) ComputePosition(item string, rd *RecursionData) (Coordinates, bool) {
	if item == i.item {
		var coordsA, foundA = rd.ComputePosition(i.a)
		var coordsB, foundB = rd.ComputePosition(i.b)
		return coordsA.Average(coordsB), foundA && foundB
	} else if item == i.a {
		var coordsItem, foundItem = rd.ComputePosition(i.item)
		var coordsB, foundB = rd.ComputePosition(i.b)
		return coordsItem.Plus(coordsItem.Minus(coordsB)), foundItem && foundB
	} else if item == i.b {
		var coordsA, foundA = rd.ComputePosition(i.a)
		var coordsItem, foundItem = rd.ComputePosition(i.item)
		return coordsItem.Plus(coordsItem.Minus(coordsA)), foundItem && foundA
	}
	return Coordinates{}, false
}

func (i InstructionBetween) ComputePositionMatch(item string, matchInfo MatchInfo, rd *RecursionData) (Coordinates, bool) {
	switch {
	case item == i.item && matchInfo.unknown == matchInfo.other.item:
		return rd.ComputePosition(matchInfo.unknown)
	case item != i.item && matchInfo.unknown != matchInfo.other.item:
		return rd.ComputePosition(matchInfo.unknown)
	default:
		return Coordinates{}, false
	}
}

func (i InstructionBetween) Letters() []string { return []string{i.item, i.a, i.b} }

func (i InstructionBetween) String() string {
	return fmt.Sprintf("(%s = %s ~ %s)", i.item, i.a, i.b)
}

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

type RecursionData struct {
	instructions map[string][]Instruction
	positions map[string]Coordinates
	lookedAt map[Instruction]bool
	depth int
}

func NewRecursionData(instructions map[string][]Instruction) RecursionData {
	return RecursionData{
		instructions,
		make(map[string]Coordinates),
		make(map[Instruction]bool),
		-1,
	}
}

func (rd *RecursionData) Log(format string, args ...any) {
	if !ENABLE_LOG {
		return
	}
	for range rd.depth {
		fmt.Print("|")
	}
	fmt.Printf(format, args...)
	fmt.Println()
}

func (rd *RecursionData) Unknowns(instruction Instruction) int {
	var unknowns = 0
	for _, letter := range instruction.Letters() {
		if _, found := rd.positions[letter]; !found {
			unknowns++
		}
	}
	return unknowns
}

type MatchInfo struct {
	original, other InstructionBetween
	unknown string
}

func (mi MatchInfo) String() string {
	return fmt.Sprintf("%s matches %s, unknown is %s", mi.original, mi.other, mi.unknown)
}

func (rd *RecursionData) FindMatch(item string, between InstructionBetween) (MatchInfo, bool) {
	var unknown1, unknown2 string
	switch item {
	case between.item:
		unknown1, unknown2 = between.a, between.b
	case between.a:
		unknown1, unknown2 = between.item, between.b
	case between.b:
		unknown1, unknown2 = between.item, between.a
	}

	for _, instruction := range rd.instructions[unknown1] {
		if rd.lookedAt[instruction] {
			continue
		}
		if other, found := instruction.(InstructionBetween); found {
			if other != between && slices.Contains(instruction.Letters(), unknown2) {
				var letters = instruction.Letters()
				var unknown = slices.DeleteFunc(letters, func (s string) bool {
					return s == unknown1 || s == unknown2
				})[0]
				return MatchInfo{original: between, other: other, unknown: unknown}, true
			}
		}
	}

	return MatchInfo{}, false
}

func (rd *RecursionData) ComputePosition(item string) (Coordinates, bool) {
	rd.depth++
	defer func(){ rd.depth-- }()
	if coords, found := rd.positions[item]; found {
		return coords, true
	}

	rd.Log("looking at item %s with instructions %v", item, rd.instructions[item])
	for _, instruction := range rd.instructions[item] {
		if rd.lookedAt[instruction] {
			continue
		} else {
			rd.lookedAt[instruction] = true
			defer func(){ rd.lookedAt[instruction] = false }()
		}

		rd.Log("looking at instruction %s", instruction)

		if coords, found := instruction.ComputePosition(item, rd); found {
			rd.Log("found coordinates %v", coords)
			return coords, true
		}

		var unknowns = rd.Unknowns(instruction)
		rd.Log("%s has %d unknowns, not solved", instruction, unknowns)

		if between, found := instruction.(InstructionBetween); found {
			rd.Log("%s is between, trying for a match", between)
			if matchInfo, matchFound := rd.FindMatch(item, between); matchFound {
				rd.Log("found match: %s", matchInfo)
				if coords, found := between.ComputePositionMatch(item, matchInfo, rd); found {
					return coords, true
				}
			}
		}
	}

	return Coordinates{}, false
}

const TO_COMPUTE = "X"

func main() {
	var instructions = assert1(ParseInstructions(os.Stdin))
	if ENABLE_LOG {
		for _, letter := range slices.Sorted(maps.Keys(instructions)) {
			fmt.Println(letter, instructions[letter])
		}
		fmt.Println()
	}
	var rd = NewRecursionData(instructions)
	if position, found := rd.ComputePosition(TO_COMPUTE); found {
		fmt.Println(position)
	} else {
		panic("item not found")
	}
}
