package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
)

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
	var intstrings = make([]string, len(p.Arguments))
	for i := range len(p.Arguments) {
		intstrings[i] = strconv.Itoa(p.Arguments[i])
	}
	return strings.Join(intstrings, " + ")
}

func (p AdditionProblem) Value() int {
	var sum = 0
	for _, n := range p.Arguments {
		sum += n
	}
	return sum
}

func (p MultiplicationProblem) String() string {
	var intstrings = make([]string, len(p.Arguments))
	for i := range len(p.Arguments) {
		intstrings[i] = strconv.Itoa(p.Arguments[i])
	}
	return strings.Join(intstrings, " * ")
}

func (p MultiplicationProblem) Value() int {
	var product = 1
	for _, n := range p.Arguments {
		product *= n
	}
	return product
}

func AppendNumbers(arguments *[][]int, fields []string) error {
	for i := range len(fields) {
		var n, err = strconv.Atoi(fields[i])
		if err != nil {
			return err
		}
		(*arguments)[i] = append((*arguments)[i], n)
	}

	return nil
}

func GetProblems(arguments [][]int, fields []string) ([]Problem, error) {
	var problems = make([]Problem, len(fields))
	for i := range len(fields) {
		switch fields[i] {
		case "+":
			problems[i] = AdditionProblem{arguments[i]}
		case "*":
			problems[i] = MultiplicationProblem{arguments[i]}
		default:
			return nil, fmt.Errorf("Invalid operation %q.", fields[i])
		}
	}

	return problems, nil
}

func ParseInput(r io.Reader) ([]Problem, error) {
	var arguments [][]int

	var scanner = bufio.NewScanner(r)
	for scanner.Scan() {
		var fields = strings.Fields(scanner.Text())
		if len(fields) == 0 {
			break
		}

		if arguments == nil {
			arguments = make([][]int, len(fields))
		}

		if fields[0] == "+" || fields[0] == "*" {
			return GetProblems(arguments, fields)
		} else {
			if err := AppendNumbers(&arguments, fields); err != nil {
				return nil, err
			}
		}
	}

	return nil, fmt.Errorf("Did not get operands.")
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
