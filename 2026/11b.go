package main

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
)

const INITIAL_ACCUMULATOR = 2026

func assert1[T any](x T, err error) T {
	if err != nil {
		panic(err)
	} else {
		return x
	}
}

type Instruction interface {
	Apply(acc int) int
	ApplyReverse(acc int) []int
	ApplyReverseRange(accs IntRange) []IntRange
}

type AdderInstruction int

func (i AdderInstruction) Apply(acc int) int {
	return acc + int(i)
}

func (i AdderInstruction) ApplyReverse(acc int) []int {
	return []int{acc - int(i)}
}

func (i AdderInstruction) ApplyReverseRange(accs IntRange) []IntRange {
	return []IntRange{{
		start: i.ApplyReverse(accs.start)[0],
		end:   i.ApplyReverse(accs.end)[0],
	}}
}

type SubtracterInstruction int

func (i SubtracterInstruction) Apply(acc int) int {
	return int(i) - acc
}

func (i SubtracterInstruction) ApplyReverse(acc int) []int {
	return []int{int(i) - acc}
}

func (i SubtracterInstruction) ApplyReverseRange(accs IntRange) []IntRange {
	return []IntRange{{
		start: i.ApplyReverse(accs.end)[0],
		end:   i.ApplyReverse(accs.start)[0],
	}}
}

type ConditionalInstruction struct {
	i         Instruction
	threshold int
	operator  rune
}

func (i ConditionalInstruction) ConditionMatches(acc int) bool {
	switch i.operator {
	case '<':
		return acc < i.threshold
	case '>':
		return acc > i.threshold
	default:
		panic(fmt.Errorf("invalid operator %c", i.operator))
	}
}

func (i ConditionalInstruction) ConditionNarrow(accs IntRange, reverse bool) (IntRange, bool) {
	switch i.operator {
	case '<':
		if reverse {
			return accs.CapMinimum(i.threshold)
		} else {
			return accs.CapMaximum(i.threshold - 1)
		}
	case '>':
		if reverse {
			return accs.CapMaximum(i.threshold)
		} else {
			return accs.CapMinimum(i.threshold + 1)
		}
	default:
		panic(fmt.Errorf("invalid operator %c", i.operator))
	}
}

func (i ConditionalInstruction) Apply(acc int) int {
	if i.ConditionMatches(acc) {
		return i.i.Apply(acc)
	} else {
		return acc
	}
}

func (i ConditionalInstruction) ApplyReverse(acc int) []int {
	var values []int
	if !i.ConditionMatches(acc) {
		values = append(values, acc)
	}

	var reversed = i.i.ApplyReverse(acc)[0]
	if i.ConditionMatches(reversed) {
		values = append(values, reversed)
	}

	return values
}

func (i ConditionalInstruction) ApplyReverseRange(accs IntRange) []IntRange {
	var values []IntRange
	if narrowed, found := i.ConditionNarrow(accs, true); found {
		values = append(values, narrowed)
	}

	var reversed = i.i.ApplyReverseRange(accs)[0]
	if narrowed, found := i.ConditionNarrow(reversed, false); found {
		values = append(values, narrowed)
	}

	return values
}

var (
	ADDITION = regexp.MustCompile(
		`acc = acc \+ (-?\d+)( if acc ([\<\>]) (-?\d+))?`)
	SUBTRACTION = regexp.MustCompile(
		`acc = (-?\d+) - acc( if acc ([\<\>]) (-?\d+))?`)
)

func MakeInstruction(instruction Instruction, subexps []string) Instruction {
	if subexps[2] == "" {
		return instruction
	} else {
		return ConditionalInstruction{
			i:         instruction,
			threshold: assert1(strconv.Atoi(subexps[4])),
			operator:  []rune(subexps[3])[0],
		}
	}
}

func ParseInstruction(line string) Instruction {
	if subexps := ADDITION.FindStringSubmatch(line); subexps != nil {
		return MakeInstruction(AdderInstruction(
			assert1(strconv.Atoi(subexps[1]))), subexps)
	} else if subexps := SUBTRACTION.FindStringSubmatch(line); subexps != nil {
		return MakeInstruction(SubtracterInstruction(
			assert1(strconv.Atoi(subexps[1]))), subexps)
	} else {
		panic(fmt.Errorf("invalid instruction line: %s", line))
	}
}

func ParseInput(r io.Reader) []Instruction {
	var instructions []Instruction
	var scanner = bufio.NewScanner(r)
	for scanner.Scan() {
		if scanner.Text() == "" {
			continue
		}
		var instruction = ParseInstruction(scanner.Text())
		instructions = append(instructions, instruction)
	}
	return instructions
}

// range of integers, both ends inclusive
type IntRange struct{ start, end int }

func (i IntRange) String() string {
	return fmt.Sprintf("%d-%d", i.start, i.end)
}

func (i IntRange) Size() int {
	return i.end - i.start + 1
}

// return a range with the elements no more than max
func (i IntRange) CapMaximum(max int) (IntRange, bool) {
	if max < i.start {
		return IntRange{}, false
	} else if max < i.end {
		return IntRange{i.start, max}, true
	} else {
		return i, true
	}
}

// return a range with the elements no less than min
func (i IntRange) CapMinimum(min int) (IntRange, bool) {
	if min > i.end {
		return IntRange{}, false
	} else if min > i.start {
		return IntRange{min, i.end}, true
	} else {
		return i, true
	}
}

func TransformReverse(ranges []IntRange, instruction Instruction) []IntRange {
	var newRanges = make([]IntRange, 0, 2*len(ranges))
	for _, r := range ranges {
		newRanges = append(newRanges, instruction.ApplyReverseRange(r)...)
	}
	slices.SortFunc(newRanges, func(a, b IntRange) int {
		return cmp.Compare(a.start, b.start)
	})

	var mergedRanges = make([]IntRange, 1, len(newRanges))
	mergedRanges[0] = newRanges[0]
	for i := 1; i < len(newRanges); i++ {
		var left = mergedRanges[len(mergedRanges)-1]
		var right = newRanges[i]

		if left.end < right.start-1 {
			mergedRanges = append(mergedRanges, right)
		} else if left.end < right.end {
			var merged = IntRange{left.start, right.end}
			mergedRanges[len(mergedRanges)-1] = merged
		} else {
			// do nothing, right is entirely within left
		}
	}
	return mergedRanges
}

func TotalSize(ranges []IntRange) int {
	var total = 0
	for _, r := range ranges {
		total += r.Size()
	}
	return total
}

func main() {
	var instructions = ParseInput(os.Stdin)
	var values = []IntRange{{INITIAL_ACCUMULATOR, INITIAL_ACCUMULATOR}}
	for i := len(instructions) - 1; i >= 0; i-- {
		values = TransformReverse(values, instructions[i])
	}
	// fmt.Println(values)
	fmt.Println(TotalSize(values))
}
