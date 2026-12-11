package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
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
}

type AdderInstruction int

func (i AdderInstruction) Apply(acc int) int {
	return acc + int(i)
}

type SubtracterInstruction int

func (i SubtracterInstruction) Apply(acc int) int {
	return int(i) - acc
}

type ConditionalInstruction struct {
	i         Instruction
	threshold int
	operator  rune
}

func (i ConditionalInstruction) Apply(acc int) int {
	var condition bool
	switch i.operator {
	case '<':
		condition = acc < i.threshold
	case '>':
		condition = acc > i.threshold
	default:
		panic(fmt.Errorf("invalid operator %c", i.operator))
	}

	if condition {
		return i.i.Apply(acc)
	} else {
		return acc
	}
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
	var acc = INITIAL_ACCUMULATOR
	for _, i := range instructions {
		acc = i.Apply(acc)
	}
	fmt.Println(acc)
}
