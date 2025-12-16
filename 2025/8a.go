package main

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

const (
	CIRCUIT_PAIRS = 1000
	NUM_LARGEST   = 3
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

func MakeSequentialSlice(size int) []int {
	var s = make([]int, size)
	for i := range size {
		s[i] = i
	}
	return s
}

type Point3D struct {
	X, Y, Z float64
}

func StringToPoint(line string) (Point3D, error) {
	var parts = strings.Split(strings.TrimSpace(line), ",")
	if len(parts) != 3 {
		return Point3D{}, fmt.Errorf("Invalid # of coordinates in %q.", line)
	}
	var coordinates, err = MapErr(parts, func(s string) (float64, error) {
		return strconv.ParseFloat(s, 64)
	})
	if err != nil {
		return Point3D{}, err
	}
	return Point3D{coordinates[0], coordinates[1], coordinates[2]}, nil
}

func (p Point3D) DistanceTo(o Point3D) float64 {
	var x, y, z = p.X - o.X, p.Y - o.Y, p.Z - o.Z
	return math.Sqrt(x*x + y*y + z*z)
}

func ReadPoints(r io.Reader) ([]Point3D, error) {
	var scanner = bufio.NewScanner(r)
	var points []Point3D
	for scanner.Scan() {
		if len(scanner.Text()) == 0 {
			continue
		}
		var point, err = StringToPoint(scanner.Text())
		if err != nil {
			return nil, err
		}
		points = append(points, point)
	}
	return points, nil
}

type PointPair struct {
	I, J     int
	Distance float64
}

func NewPointPair(points []Point3D, i, j int) PointPair {
	return PointPair{i, j, points[i].DistanceTo(points[j])}
}

func SortedPairs(points []Point3D) []PointPair {
	var pairs = make([]PointPair, 0, len(points)*(len(points)-1)/2)
	for i := range points {
		for j := i + 1; j < len(points); j++ {
			pairs = append(pairs, NewPointPair(points, i, j))
		}
	}
	slices.SortFunc(pairs, func(pp1, pp2 PointPair) int {
		return cmp.Compare(pp1.Distance, pp2.Distance)
	})
	return pairs
}

func JoinPairs(points []Point3D, pairs []PointPair, joins int) [][]int {
	var circuits = Map(MakeSequentialSlice(len(points)), func(i int) map[int]bool {
		return map[int]bool{i: true}
	})
	for i := range min(len(pairs), joins) {
		var pair = pairs[i]
		for j := range circuits[pair.J] {
			circuits[pair.I][j] = true
		}
		for k := range circuits[pair.I] {
			circuits[k] = circuits[pair.I]
		}
	}

	var uniqueCircuits = make([][]int, 0, len(points))
	var accountedFor = make([]bool, len(points))
	for i := range len(points) {
		if accountedFor[i] {
			continue
		}

		var circuit = slices.Collect(maps.Keys(circuits[i]))
		for _, box := range circuit {
			accountedFor[box] = true
		}
		uniqueCircuits = append(uniqueCircuits, circuit)
	}
	slices.SortFunc(uniqueCircuits, func(i, j []int) int {
		// reverse cmp to sort highest to lowest
		return cmp.Compare(len(j), len(i))
	})
	return uniqueCircuits
}

func main() {
	var points, err = ReadPoints(os.Stdin)
	if err != nil {
		log.Fatalln(err)
	}
	var pairs = SortedPairs(points)
	var circuits = JoinPairs(points, pairs, CIRCUIT_PAIRS)
	var product = 1
	for i := range min(len(circuits), NUM_LARGEST) {
		product *= len(circuits[i])
	}
	fmt.Println(product)
}
