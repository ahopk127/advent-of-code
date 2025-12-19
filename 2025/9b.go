package main

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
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

func (p Point2D) String() string {
	return fmt.Sprintf("<%d, %d>", p.X, p.Y)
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

type HorizontalEdge struct {
	X1, X2, Y int
}

func (he HorizontalEdge) String() string {
	return fmt.Sprintf("<%d-%d, %d>", he.X1, he.X2, he.Y)
}

type VerticalEdge struct {
	X, Y1, Y2 int
}

func (ve VerticalEdge) String() string {
	return fmt.Sprintf("<%d, %d-%d>", ve.X, ve.Y1, ve.Y2)
}

func (e VerticalEdge) EdgeType(y int) (int, bool) {
	if e.Y1 == y {
		return -1, true // top
	} else if e.Y1 < y && y < e.Y2 {
		return 0, true // middle
	} else if y == e.Y2 {
		return +1, true // bottom
	} else {
		return 0, false // not contained
	}
}

func GetEdges(pts []Point2D) ([]VerticalEdge, []HorizontalEdge) {
	var vedges = make([]VerticalEdge, 0, len(pts)/2)
	var hedges = make([]HorizontalEdge, 0, len(pts)/2)
	for i, point := range pts {
		var next = pts[(i+1)%len(pts)]
		if point.X == next.X {
			vedges = append(vedges, VerticalEdge{
				point.X, min(point.Y, next.Y), max(point.Y, next.Y)})
		} else if point.Y == next.Y {
			hedges = append(hedges, HorizontalEdge{
				min(point.X, next.X), max(point.X, next.X), point.Y})
		} else {
			log.Printf("points %v, %v don't make an edge.\n", point, next)
		}
	}

	if len(vedges)%2 != 0 {
		log.Fatalln("Odd number of vertical edges")
	}
	if len(hedges)%2 != 0 {
		log.Fatalln("Odd number of horizontal edges")
	}
	slices.SortFunc(vedges, func(a, b VerticalEdge) int {
		return cmp.Compare(a.X, b.X)
	})
	slices.SortFunc(hedges, func(a, b HorizontalEdge) int {
		return cmp.Compare(a.Y, b.Y)
	})
	return vedges, hedges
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

func pointInside(x, y int, vedges []VerticalEdge) bool {
	var c = func(e VerticalEdge, x int) int { return cmp.Compare(e.X, x) }
	var index, found = slices.BinarySearchFunc(vedges, x, c)

	var inside = false
	var last_cornertype = 0
	for _, e := range vedges[:index] {
		var edgeType, contains = e.EdgeType(y)
		if !contains {
			continue
		}
		if edgeType == 0 {
			inside = !inside
		} else {
			if edgeType != -last_cornertype {
				inside = !inside
			}
			last_cornertype = edgeType
		}
	}

	if found {
		var _, leftOnEdge = vedges[index].EdgeType(y)
		if leftOnEdge {
			inside = true
		}
	}

	return inside
}

func lineInsideNoEdge(x1, x2, y int, vedges []VerticalEdge) bool {
	if !pointInside(x1, y, vedges) {
		return false
	}

	var c = func(e VerticalEdge, x int) int { return cmp.Compare(e.X, x) }
	var leftIndex, _ = slices.BinarySearchFunc(vedges, x1+1, c)
	var rightIndex, _ = slices.BinarySearchFunc(vedges, x2-1, c)

	if leftIndex > rightIndex {
		return true
	}

	for _, e := range vedges[leftIndex:rightIndex] {
		var _, contains = e.EdgeType(y)
		if contains {
			return false
		}
	}
	return true
}

func RectInside(c1, c2 Point2D, vedges []VerticalEdge) bool {
	var min_x = min(c1.X, c2.X)
	var max_x = max(c1.X, c2.X)
	var min_y = min(c1.Y, c2.Y)
	var max_y = max(c1.Y, c2.Y)

	for y := min_y + 1; y < max_y; y++ {
		if !lineInsideNoEdge(min_x, max_x, y, vedges) {
			return false
		}
	}
	return true
}

func LargestArea(pts []Point2D, vedges []VerticalEdge) int {
	var largestArea int = 0

	var rectsChecked = 0
	var maxRects = len(pts) * (len(pts) - 1) / 2

	for i := range len(pts) {
		for j := i + 1; j < len(pts); j++ {
			var area = pts[i].Area(pts[j])
			if area > largestArea && RectInside(pts[i], pts[j], vedges) {
				largestArea = area
			}

			rectsChecked++
			if rectsChecked%1000 == 0 {
				fmt.Printf("Checked %d/%d...\n", rectsChecked, maxRects)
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
	var vedges, _ = GetEdges(pts)
	fmt.Println(LargestArea(pts, vedges))
}
