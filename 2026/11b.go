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
}

type AdderInstruction int

func (i AdderInstruction) Apply(acc int) int {
	return acc + int(i)
}

func (i AdderInstruction) ApplyReverse(acc int) []int {
	return []int{acc - int(i)}
}

type SubtracterInstruction int

func (i SubtracterInstruction) Apply(acc int) int {
	return int(i) - acc
}

func (i SubtracterInstruction) ApplyReverse(acc int) []int {
	return []int{int(i) - acc}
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

func main() {
	var instructions = ParseInput(os.Stdin)
	var values = map[int]bool{INITIAL_ACCUMULATOR: true}
	for i := len(instructions) - 1; i >= 0; i-- {
		var instruction = instructions[i]
		var newValues = make(map[int]bool, 2*len(values))
		for v, _ := range values {
			for _, newV := range instruction.ApplyReverse(v) {
				newValues[newV] = true
			}
		}
		fmt.Printf("After %d instruction(s), there are %d value(s).\n",
			len(instructions)-i, len(newValues))
		values = newValues
	}
	var keys = slices.Sorted(maps.Keys(values))
	fmt.Println(keys)
	fmt.Println(len(keys))
}
