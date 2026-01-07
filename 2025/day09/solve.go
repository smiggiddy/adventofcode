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

func partOne(g string) {
	l := strings.Split(g, "\n")

	largestArea := 0
	for i := range l {
		posOne := strings.Split(l[i], ",")
		x1, _ := strconv.Atoi(posOne[0])
		y1, _ := strconv.Atoi(posOne[1])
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

}

func insideGrid(edge []int, xp, xy int) {
	c := 0

	for e := range edges {

	}

}
func partTwo(g string) {
	l := strings.Split(g, "\n")

	largestArea := 0
	for i := range l {
		posOne := strings.Split(l[i], ",")
		x1, _ := strconv.Atoi(posOne[0])
		y1, _ := strconv.Atoi(posOne[1])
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

}

func main() {
	// g := aoctools.LoadFile("./day09/sample.txt")
	g := aoctools.LoadFile("./day09/input.txt")
	partOne(g)
}
