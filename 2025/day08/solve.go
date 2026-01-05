package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/smiggiddy/2025-aoc/aoctools"
)

type battery struct {
	// x, y, z   int
	xyz string
	c   *circuit
}

type circuit struct {
	batteries []battery
}

type comparisons struct {
	b1, b2   battery
	distance int
}

func getDistance(b1, b2 battery) int {
	b1x, b1y, b1z := splitString(b1.xyz)
	b2x, b2y, b2z := splitString(b2.xyz)

	x := float64((b1x - b2x) * (b1x - b2x))
	y := float64((b1y - b2y) * (b1y - b2y))
	z := float64((b1z - b2z) * (b1z - b2z))

	distance := math.Sqrt(x + y + z)

	return int(distance)

}

func splitString(s string) (int, int, int) {
	str := strings.TrimSpace(s)
	l := strings.Split(str, ",")
	x, _ := strconv.Atoi(l[0])
	y, _ := strconv.Atoi(l[1])
	z, _ := strconv.Atoi(l[2])

	return x, y, z

}

func getBatts(d string) (batts []battery) {
	lines := strings.SplitSeq(d, "\n")

	for l := range lines {
		batt := battery{
			xyz: l,
		}
		batts = append(batts, batt)
	}
	return

}

func addToCircuit(batts comparisons) circuit {

	b1 := &batts.b1.c
	b2 := &batts.b2.c

	if b1 == nil {
		d.batteries = append(d.batteries, batts.b1)
		batts.b1.inCircuit = true
	}

	if b2 == nil {
		d.batteries = append(d.batteries, batts.b2)
		batts.b2.inCircuit = true
	}

}

func main() {
	data := aoctools.LoadFile("./day08/sample.txt")
	batts := getBatts(data)

	var distances []comparisons
	visited := make(map[int]bool)

	for r := range len(batts) {
		dist := 0
		for i := range batts {
			if i == r {
				continue
			}

			d := getDistance(batts[r], batts[i])
			c := comparisons{
				b1:       batts[r],
				b2:       batts[i],
				distance: d,
			}
			if _, ok := visited[d]; !ok {
				distances = append(distances, c)
				visited[d] = true
			}
			if dist == 0 {
				dist = d
			}
			dist = min(d, dist)
		}

	}

	slices.SortFunc(distances, func(a, b comparisons) int {
		return cmp.Compare(a.distance, b.distance)
	})
	count := 0
	circuits := make([]circuit)

	for i := range distances {
		addToCircuit(distances[i])
	}
	fmt.Println(circuitOne)

}
