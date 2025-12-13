package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

func Map[T1, T2 any](input []T1, m func(T1) T2) []T2 {
	var output = make([]T2, len(input))
	for i := range len(input) {
		output[i] = m(input[i])
	}
	return output
}

func MapErr[T1, T2 any](input []T1, m func(T1) (T2, error)) ([]T2, error) {
	var output = make([]T2, len(input))
	var errs = make([]error, len(input))
	for i := range len(input) {
		output[i], errs[i] = m(input[i])
	}
	return output, errors.Join(errs...)
}

type Problem interface {
	Value() int
}

type AdditionProblem struct {
	Arguments []int
}

type MultiplicationProblem struct {
	Arguments []int
}

func (p AdditionProblem) String() string {
	return strings.Join(Map(p.Arguments, strconv.Itoa), " + ")
}

func (p AdditionProblem) Value() int {
	var sum = 0
	for _, n := range p.Arguments {
		sum += n
	}
	return sum
}

func (p MultiplicationProblem) String() string {
	return strings.Join(Map(p.Arguments, strconv.Itoa), " * ")
}

func (p MultiplicationProblem) Value() int {
	var product = 1
	for _, n := range p.Arguments {
		product *= n
	}
	return product
}

func GetLines(r io.Reader) (numericLines []string, operators []string, err error) {
	var scanner = bufio.NewScanner(r)
	for scanner.Scan() {
		if !strings.ContainsFunc(scanner.Text(), unicode.IsSpace) {
			continue
		}

		var firstNonSpace = strings.TrimSpace(scanner.Text())[0]
		if firstNonSpace == '+' || firstNonSpace == '*' {
			operators = strings.Fields(scanner.Text())
			return numericLines, operators, nil
		} else {
			numericLines = append(numericLines, scanner.Text())
		}
	}

	return numericLines, operators, fmt.Errorf("No operator line in input.")
}

func SplitBySpaces(line string, spaces []int) []string {
	var parts = make([]string, len(spaces)+1)

	var spaceIndex = -1
	for i, nextSpaceIndex := range spaces {
		parts[i] = line[spaceIndex+1 : nextSpaceIndex]
		spaceIndex = nextSpaceIndex
	}
	parts[len(spaces)] = line[spaceIndex+1:]
	return parts
}

func SplitBySharedSpace(lines []string) [][]string {
	if len(lines) == 0 {
		return nil
	}

	var spaces = make([]int, len(lines[0]))
	for i := range len(lines[0]) {
		spaces[i] = i
	}

	for _, line := range lines {
		spaces = slices.DeleteFunc(spaces, func(i int) bool {
			return !unicode.IsSpace(rune(line[i]))
		})
	}

	return Map(lines, func(line string) []string {
		return SplitBySpaces(line, spaces)
	})
}

func Transpose[E any](input [][]E) [][]E {
	if len(input) == 0 {
		return nil
	}

	var transposed = make([][]E, len(input[0]))
	for j := range len(transposed) {
		transposed[j] = make([]E, len(input))
	}

	for i := range len(input) {
		for j := range len(input[0]) {
			transposed[j][i] = input[i][j]
		}
	}

	return transposed
}

func GetNumbers(rows []string) ([]int, error) {
	if len(rows) == 0 {
		return nil, nil
	}

	var runeRows = Map(rows, func(s string) []rune { return []rune(s) })
	var transposed = Transpose(runeRows)
	var numberStrings = Map(transposed, func(r []rune) string {
		return strings.TrimSpace(string(r))
	})
	return MapErr(numberStrings, strconv.Atoi)
}

func GetProblems(numbers [][]int, operators []string) ([]Problem, error) {
	if len(numbers) != len(operators) {
		return nil, fmt.Errorf("Numbers %v and operators %v do not match.",
			numbers, operators)
	}

	var problems = make([]Problem, len(numbers))
	for i := range len(numbers) {
		switch operators[i] {
		case "+":
			problems[i] = AdditionProblem{numbers[i]}
		case "*":
			problems[i] = MultiplicationProblem{numbers[i]}
		default:
			return nil, fmt.Errorf("Invalid operator %q.", operators[i])
		}
	}
	return problems, nil
}

func ParseInput(r io.Reader) ([]Problem, error) {
	numericLines, operators, err := GetLines(r)
	if err != nil {
		return nil, err
	}
	splitNumericLines := Transpose(SplitBySharedSpace(numericLines))
	numbers, err := MapErr(splitNumericLines, GetNumbers)
	if err != nil {
		return nil, err
	}
	return GetProblems(numbers, operators)
}

func main() {
	problems, err := ParseInput(os.Stdin)
	if err != nil {
		log.Fatalln(err)
	}

	var sum = 0
	for _, p := range problems {
		sum += p.Value()
	}
	fmt.Println(sum)
}
