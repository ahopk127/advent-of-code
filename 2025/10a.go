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

func addMissing(n int, combo []int) [][]int {
	var newCombos [][]int
	var firstNewElement int = 0
	if len(combo) != 0 {
		firstNewElement = combo[len(combo)-1] + 1
	}
	for i := firstNewElement; i < n; i++ {
		var newCombo = make([]int, len(combo)+1)
		copy(newCombo, combo)
		newCombo[len(combo)] = i
		newCombos = append(newCombos, newCombo)
	}
	return newCombos
}

func Combinations(n, k int) [][]int {
	if n < 0 || k < 0 || n < k {
		panic("invalid combination arguments")
	}

	var combinations = [][]int{nil}
	for range k {
		var newCombos [][]int
		for _, c := range combinations {
			newCombos = append(newCombos, addMissing(n, c)...)
		}
		combinations = newCombos
	}
	return combinations
}

type Machine struct {
	// Each bit in the numbers represents a light.
	NumLights    int
	DesiredState uint64
	Buttons      []uint64
}

func (m Machine) String() string {
	return fmt.Sprintf("[%0[1]*[2]b]-%0[1]*[3]b",
		m.NumLights, m.DesiredState, m.Buttons)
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
			var button, err = parseButton(part)
			if err != nil {
				return m, err
			}
			m.Buttons = append(m.Buttons, button)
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

func parseButton(s string) (uint64, error) {
	var button uint64
	for part := range strings.SplitSeq(s[1:len(s)-1], ",") {
		var n, err = strconv.Atoi(part)
		if err != nil {
			return 0, err
		}
		button |= 1 << n
	}
	return button, nil
}

func TryButtons(m Machine, buttons []int) bool {
	var lights uint64 = 0
	for _, b := range buttons {
		lights ^= m.Buttons[b]
	}
	return lights == m.DesiredState
}

func FewestButtons(m Machine) int {
	for presses := range len(m.Buttons) + 1 {
		for _, combination := range Combinations(len(m.Buttons), presses) {
			if TryButtons(m, combination) {
				log.Println(combination, "works for", m)
				return presses
			}
		}
	}

	panic(fmt.Errorf("No combination worked for %v", m))
}

func main() {
	var machines, err = ReadMachines(os.Stdin)
	if err != nil {
		log.Fatalln(err)
	}

	var sum = 0
	for _, m := range machines {
		sum += FewestButtons(m)
	}
	fmt.Println(sum)
}
