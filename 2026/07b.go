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

const (
	ENABLE_LOG = false
	ITEM_TO_SEARCH_FOR = "X"
)

func assert1[T any](x T, err error) T {
	if err != nil {
		panic(err)
	} else {
		return x
	}
}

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
	// Using my info, try to find the position of ITEM
	ComputePosition(item string, rd *RecursionData) (Coordinates, bool)
	// Return a list of all items I contain
	Letters() []string
}

// The instruction "ITEM is at COORDS"
type InstructionAt struct{ item string; coords Coordinates }

func (i InstructionAt) ComputePosition(item string, rd *RecursionData) (Coordinates, bool) {
	return i.coords, item == i.item
}

func (i InstructionAt) Letters() []string { return []string{i.item} }

func (i InstructionAt) String() string {
	return fmt.Sprintf("(%s = %v)", i.item, i.coords)
}

// The instruction ITEM is OFFSET from START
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

// The instruction ITEM is between A and B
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

// Like ComputePosition, but for the special case where I have two betweens with two linked unknowns
func (i InstructionBetween) ComputePositionMatch(item string, matchInfo MatchInfo, rd *RecursionData) (Coordinates, bool) {
	var position, found = rd.ComputePosition(matchInfo.unknown)
	if !found {
		return Coordinates{}, false
	}
	var offset Coordinates

	// let X be unknown, K be known (its position is the variable position),
	// A and B be links in i, C and D be their equivalents in other
	switch {
	case item == i.item && matchInfo.unknown == matchInfo.other.item:
		// A - X - B
		// |o1 | o2|
		// C - K - D
		offset = matchInfo.offset1.Average(matchInfo.offset2)
	case item != i.item && matchInfo.unknown != matchInfo.other.item && i.item != matchInfo.join1:
		// X - A - B
		// | o1| o2|
		// K - C - D
		offset = matchInfo.offset1.Plus(matchInfo.offset1.Minus(matchInfo.offset2))
	case item != i.item && matchInfo.unknown != matchInfo.other.item && i.item == matchInfo.join1:
		// X - B - A
		// | o2| o1|
		// K - D - C
		offset = matchInfo.offset2.Plus(matchInfo.offset2.Minus(matchInfo.offset1))
	default:
		panic("unrecognized match case")
	}
	return position.Minus(offset), true
}

func (i InstructionBetween) Letters() []string { return []string{i.item, i.a, i.b} }

func (i InstructionBetween) String() string {
	return fmt.Sprintf("(%s = %s ~ %s)", i.item, i.a, i.b)
}

// Regular expressions for the input patterns
var (
	AT      = regexp.MustCompile(`(\w+) is at (\d+),(\d+)`)
	FROM    = regexp.MustCompile(`(\w+) is ([+-]\d+),([+-]\d+) from (\w+)`)
	BETWEEN = regexp.MustCompile(`(\w+) is between (\w+) and (\w+)`)
)

// Parse a line and return the associated Instruction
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

// Get all instructions from a reader
// the format is a map from items to all the instructions that contain them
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
	// The instructions that were parsed from the input
	instructions map[string][]Instruction
	// A cache for the results of OffsetGroup
	offsetGroups map[string]map[string]Coordinates
	// A cache for the positions of found items
	positions map[string]Coordinates
	// Which items have been looked at (to avoid infinite recursion)
	lookedAt map[Instruction]bool
	// The depth of recursive calls (for logging)
	depth int
}

func NewRecursionData(instructions map[string][]Instruction) RecursionData {
	return RecursionData{
		instructions,
		make(map[string]map[string]Coordinates),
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

// Accepts an item, and finds every item a known offset from it
// Returns a map mapping items to this offset from the original
func (rd *RecursionData) OffsetGroup(item string) map[string]Coordinates {
	if cachedGroup, found := rd.offsetGroups[item]; found {
		return cachedGroup
	}

	var group = make(map[string]Coordinates)
	rd.addToOffsetGroup(item, Coordinates{}, group)
	rd.offsetGroups[item] = group
	return group
}

// Adds item to the offset group with the specified offset.
// Recursively calls itself on all items connected to item by a from rule,
// computing their offsets from the original and passing them as arguments
func (rd *RecursionData) addToOffsetGroup(item string, offset Coordinates, group map[string]Coordinates) {
	if _, found := group[item]; found {
		return
	}

	group[item] = offset
	for _, instruction := range rd.instructions[item] {
		var from, ok = instruction.(InstructionFrom)
		if !ok {
			continue
		}

		var fromOffset Coordinates
		var other string
		if item == from.item {
			fromOffset = offset.Minus(from.offset)
			other = from.start
		} else if item == from.start {
			fromOffset = offset.Plus(from.offset)
			other = from.item
		} else {
			panic("should be unreachable")
		}
		rd.addToOffsetGroup(other, fromOffset, group)
	}
}

type MatchInfo struct {
	// The between instructions that are being matched
	// original contains 'X', other contains 'K',
	original, other InstructionBetween
	// The two offsets between 'A'-'C' and 'B'-'D'
	offset1, offset2 Coordinates
	// The 'K', which needs to be computed before determining anything
	unknown string
	// The item that corresponds to 'C' in the diagram.
	// Used to distinguish A/C from B/D.
	// Thanks to how I order the unknowns, we already know which is A and which is B.
	join1 string
}

func (mi MatchInfo) String() string {
	return fmt.Sprintf(
		"%s matches %s, should compute %s, offsets are %s: %s, other: %s",
		mi.original, mi.other, mi.unknown, mi.join1, mi.offset1, mi.offset2,
	)
}

// Try to find a match linking between & containing the provided joins
func (rd *RecursionData) FindMatchContaining(item string, between InstructionBetween, potentialJoin1, potentialJoin2 string) (InstructionBetween, bool) {
	for _, instruction := range rd.instructions[potentialJoin1] {
		if rd.lookedAt[instruction] {
			continue
		}
		other, ok := instruction.(InstructionBetween)
		if !ok {
			continue
		}

		if other != between && slices.Contains(other.Letters(), potentialJoin2) {
			return other, true
		}
	}

	return InstructionBetween{}, false
}

// Given a between instruction, find the one that it links to in a pattern like:
// X - A - B      A - X - B
// | o1| o2|  or  |o1 | o2|
// K - C - D      C - K - D
// where A-C and B-D are a known offset apart.
// With this match known, I can find X given K.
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

	var group1 = rd.OffsetGroup(unknown1)
	var group2 = rd.OffsetGroup(unknown2)

	for potentialJoin1, offset1 := range group1 {
		for potentialJoin2, offset2 := range group2 {
			var other, found = rd.FindMatchContaining(item, between, potentialJoin1, potentialJoin2)
			if !found {
				continue
			}

			var unknown = slices.DeleteFunc(other.Letters(), func (s string) bool {
				return s == potentialJoin1 || s == potentialJoin2
			})[0]
			return MatchInfo{
				original: between, other: other,
				offset1: offset1, offset2: offset2,
				join1: potentialJoin1, unknown: unknown,
			}, true
		}
	}

	return MatchInfo{}, false
}

// Attempt to find item using a between match on instruction.
func (rd *RecursionData) TryFindMatch(item string, instruction Instruction) (Coordinates, bool) {
	between, ok := instruction.(InstructionBetween)
	if !ok {
		return Coordinates{}, false
	}

	rd.Log("%s is between, trying for a match", between)
	matchInfo, found := rd.FindMatch(item, between)
	if !found {
		return Coordinates{}, false
	}

	rd.Log("found match: %s", matchInfo)
	return between.ComputePositionMatch(item, matchInfo, rd)
}

// Recursively compute the position of the provided item.
// Will try both Instruction's ComputePosition method
// and InstructionBetween's ComputePositionMatch method with a valid match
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
			rd.positions[item] = coords
			return coords, true
		} else if coords, found := rd.TryFindMatch(item, instruction); found {
			rd.Log("found coordinates %v by match", coords)
			rd.positions[item] = coords
			return coords, true
		}

	}

	return Coordinates{}, false
}

func main() {
	var instructions = assert1(ParseInstructions(os.Stdin))
	if ENABLE_LOG {
		for _, letter := range slices.Sorted(maps.Keys(instructions)) {
			fmt.Println(letter, instructions[letter])
		}
		fmt.Println()
	}
	var rd = NewRecursionData(instructions)
	if position, found := rd.ComputePosition(ITEM_TO_SEARCH_FOR); found {
		fmt.Println(position)
	} else {
		panic("item not found")
	}
}
