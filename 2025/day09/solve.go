// struggling with part 2
// sample inputs below
// https://www.reddit.com/r/adventofcode/comments/1pi36pq/2025_day_9_part_2_more_examples_to_soften_your/
package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/smiggiddy/adventofcode/aoctools"
)

func Abs(one, two int) int {
	numOne := float64(one)
	numTwo := float64(two)

	r := math.Abs(numOne - numTwo)

	return int(r)
}

func partOne(g string) [][]int {
	l := strings.Split(g, "\n")
	grid := make([][]int, 0)

	largestArea := 0
	for i := range l {
		posOne := strings.Split(l[i], ",")
		x1, _ := strconv.Atoi(posOne[0])
		y1, _ := strconv.Atoi(posOne[1])
		edge := []int{x1, y1}
		grid = append(grid, edge)
		for j := range l {
			if j > i {
				posTwo := strings.Split(l[j], ",")
				x2, _ := strconv.Atoi(posTwo[0])
				y2, _ := strconv.Atoi(posTwo[1])
				area := (Abs(x1, x2) + 1) * (Abs(y1, y2) + 1)

				if area > largestArea {
					largestArea = area
				}
			}
		}
	}
	fmt.Println("Part one", largestArea)
	return grid
}

func insideGrid(edges [][]int, xp, yp int) bool {
	c := 0
	var extra int

	for i := range edges {
		extra = (i + 1) % len(edges)
		x1 := float64(edges[i][0])
		y1 := float64(edges[i][1])
		x2 := float64(edges[extra][0])
		y2 := float64(edges[extra][1])
		fxp := float64(xp)
		fyp := float64(yp)

		if (fyp < y1) != (fyp < y2) &&
			fxp < x1+(fyp-y1)/(y2-y1)*(x2-x1) {
			c += 1
		}

	}

	return c%2 == 1
}
func partTwo(grid [][]int, g string) {
	l := strings.Split(g, "\n")

	area := 0
	for i := range l {
		posOne := strings.Split(l[i], ",")
		x1, _ := strconv.Atoi(posOne[0])
		y1, _ := strconv.Atoi(posOne[1])

		for j := range l {
			if j > i {
				posTwo := strings.Split(l[j], ",")
				x2, _ := strconv.Atoi(posTwo[0])
				y2, _ := strconv.Atoi(posTwo[1])

				if !insideGrid(grid, x1, y1) || !insideGrid(grid, x2, y2) {
					continue
				}

				a := (Abs(x1, x2) + 1) * (Abs(y1, y2) + 1)

				if a > area {
					area = a
				}
			}
		}
	}
	fmt.Println("Part two", area)
}

func main() {
	// wrong and too high 1869248381
	g := aoctools.LoadFile("./day09/sample2.txt")
	// g := aoctools.LoadFile("./day09/input.txt")
	grid := partOne(g)
	partTwo(grid, g)
}
