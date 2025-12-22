package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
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

type Point2D struct {
	X, Y int
}

func SideLength(x, y int) int {
	if x < y {
		return y - x + 1
	} else {
		return x - y + 1
	}
}

func (p Point2D) Area(o Point2D) int {
	return SideLength(p.X, o.X) * SideLength(p.Y, o.Y)
}

func StringToPoint(line string) (Point2D, error) {
	var parts = strings.Split(strings.TrimSpace(line), ",")
	if len(parts) != 2 {
		return Point2D{}, fmt.Errorf("Invalid # of coordinates in %q.", line)
	}
	var coordinates, err = MapErr(parts, strconv.Atoi)
	if err != nil {
		return Point2D{}, err
	}
	return Point2D{coordinates[0], coordinates[1]}, nil
}

func ReadPoints(r io.Reader) ([]Point2D, error) {
	var scanner = bufio.NewScanner(r)
	var points []Point2D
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

func LargestArea(pts []Point2D) int {
	var largestArea int = 0
	for i := range len(pts) {
		for j := i + 1; j < len(pts); j++ {
			var area = pts[i].Area(pts[j])
			if area > largestArea {
				largestArea = area
			}
		}
	}

	return largestArea
}

func main() {
	var pts, err = ReadPoints(os.Stdin)
	if err != nil {
		log.Fatalln(err)
	}
	fmt.Println(LargestArea(pts))
}
