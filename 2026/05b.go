package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"strconv"
	"strings"
)

const MAX_VALUE = 9999

func assert1[T any](x T, err error) T {
	if err != nil {
		panic(err)
	} else {
		return x
	}
}

func mapSlice[I, O any, S ~[]I](s S, mapper func(I) O) []O {
	var output = make([]O, len(s))
	for i := range len(s) {
		output[i] = mapper(s[i])
	}
	return output
}

func parseButton(button string) func(int) int {
	var insideBrackets = button[1 : len(button)-1]
	if insideBrackets[0] == '*' {
		var multiplier = assert1(strconv.Atoi(insideBrackets[1:]))
		return func(a int) int { return a * multiplier }
	} else if insideBrackets[0] == '/' {
		var divider = assert1(strconv.Atoi(insideBrackets[1:]))
		return func(a int) int { return a / divider }
	} else if left, right, found := strings.Cut(insideBrackets, "->"); found {
		return func(a int) int {
			var replaced = strings.ReplaceAll(strconv.Itoa(a), left, right)
			return assert1(strconv.Atoi(replaced))
		}
	} else if insideBrackets == "oct" {
		return func(a int) int {
			var octalString = strconv.FormatInt(int64(a), 8)
			return assert1(strconv.Atoi(octalString))
		}
	} else if insideBrackets == "bksp" {
		return func(a int) int { return a / 10 }
	} else {
		var newDigits = assert1(strconv.Atoi(insideBrackets))
		var multiplier = 1
		for range len(insideBrackets) {
			multiplier *= 10
		}
		return func(a int) int { return a*multiplier + newDigits }
	}
}

func tryAll(values map[int]bool, buttons []func(int) int) map[int]bool {
	var newValues = maps.Clone(values)
	for v, found := range values {
		if !found {
			continue
		}
		for _, b := range buttons {
			var nextValue = b(v)
			if nextValue <= MAX_VALUE {
				newValues[b(v)] = true
			}
		}
	}
	return newValues
}

func main() {
	var scanner = bufio.NewScanner(os.Stdin)
	scanner.Scan()
	var buttonStrings = strings.Fields(scanner.Text())
	var buttons = mapSlice(buttonStrings, parseButton)

	var possibleValues = map[int]bool{0: true}
	for {
		var nextValues = tryAll(possibleValues, buttons)
		if maps.Equal(possibleValues, nextValues) {
			break
		} else {
			possibleValues = nextValues
		}
	}

	var sum = 0
	for v, found := range possibleValues {
		if found {
			// fmt.Print(v, " ")
			sum += v
		}
	}
	// fmt.Println()
	fmt.Println(sum)
}
