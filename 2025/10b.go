package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

func Sum(n []int) int {
	var sum = 0
	for i := range n {
		sum += n[i]
	}
	return sum
}

type Optional[T any] struct {
	Present bool
	Value   T
}

type Machine struct {
	// Each bit in the numbers represents a light.
	NumLights    int
	DesiredState uint64
	Buttons      [][]int
	Joltage      []int
}

func (m Machine) String() string {
	return fmt.Sprintf("[%0[1]*[2]b]-%d-%d",
		m.NumLights, m.DesiredState, m.Buttons, m.Joltage)
}

func MachineFromLine(line string) (Machine, error) {
	var m Machine
	for part := range strings.FieldsSeq(line) {
		if len(part) == 0 {
			continue
		}
		switch part[0] {
		case '[':
			m.DesiredState = parseLights(part)
			m.NumLights = len(part) - 2
		case '(':
			var button, err = parseNumbers(part[1 : len(part)-1])
			if err != nil {
				return m, err
			}
			m.Buttons = append(m.Buttons, button)
		case '{':
			var joltage, err = parseNumbers(part[1 : len(part)-1])
			if err != nil {
				return m, err
			}
			m.Joltage = joltage
		}
	}
	return m, nil
}

func ReadMachines(r io.Reader) ([]Machine, error) {
	var scanner = bufio.NewScanner(r)
	var machines []Machine
	for scanner.Scan() {
		if len(scanner.Text()) == 0 {
			continue
		}
		var machine, err = MachineFromLine(scanner.Text())
		if err != nil {
			return nil, err
		}
		machines = append(machines, machine)
	}
	return machines, scanner.Err()
}

func parseLights(s string) uint64 {
	var lights uint64
	for i := range len(s) - 2 {
		if s[i+1] == '#' {
			lights |= 1 << i
		}
	}
	return lights
}

func parseNumbers(s string) ([]int, error) {
	var nums []int
	for part := range strings.SplitSeq(s, ",") {
		var n, err = strconv.Atoi(part)
		if err != nil {
			return nil, err
		}
		nums = append(nums, n)
	}
	return nums, nil
}

const MAX_LIGHTS = 16

func BestPresses(m Machine) int {
	var counters = make([]int, len(m.Joltage))
	var presses = make([]int, len(m.Buttons))
	var cache = make(map[[MAX_LIGHTS]int]Optional[[]int])
	var c = 0
	var best, found = bestPresses(m, counters, presses, cache, &c)
	if !found {
		panic(fmt.Errorf("Machine %v has no path.", m))
	}
	log.Printf("Found solution with %d presses: %d\n", Sum(best), best)
	log.Println("Solution took", c, "calls.")
	return Sum(best)
}

func bestPresses(m Machine, counters, presses []int, cache map[[MAX_LIGHTS]int]Optional[[]int], c *int) ([]int, bool) {
	var arrayPresses [MAX_LIGHTS]int
	copy(arrayPresses[:len(presses)], presses)
	if best, found := cache[arrayPresses]; found {
		return best.Value, best.Present
	}

	*c++
	if *c%1000000 == 0 {
		log.Println(*c/1000000, "Mcalls, cache size", len(cache), "- trying", presses, "→", counters)
	}

	if slices.Equal(counters, m.Joltage) {
		cache[arrayPresses] = Optional[[]int]{Value: presses, Present: true}
		return presses, true
	}

	var best []int = nil
	var bestLength int = math.MaxInt
OUTER:
	for i, btn := range m.Buttons {
		var newPresses = slices.Clone(presses)
		newPresses[i] += 1
		var newCounters = slices.Clone(counters)
		for _, i := range btn {
			newCounters[i] += 1
			if newCounters[i] > m.Joltage[i] {
				continue OUTER
			}
		}

		var localBest, found = bestPresses(m, newCounters, newPresses, cache, c)
		if found && Sum(localBest) < bestLength {
			best = localBest
			bestLength = Sum(localBest)
		}
	}

	cache[arrayPresses] = Optional[[]int]{Value: best, Present: best != nil}
	return best, best != nil
}

func main() {
	var machines, err = ReadMachines(os.Stdin)
	if err != nil {
		log.Fatalln(err)
	}

	var sum = 0
	for i, m := range machines {
		log.Printf("Machine %d/%d: %v\n", i, len(machines), m)
		sum += BestPresses(m)
	}
	fmt.Println(sum)
}
