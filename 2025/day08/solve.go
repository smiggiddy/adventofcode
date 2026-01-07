package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/smiggiddy/adventofcode/aoctools"
)

type battery struct {
	// x, y, z   int
	xyz string
	c   *circuit
}

type circuit struct {
	batteries []*battery
}

type comparisons struct {
	b1, b2   *battery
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

func addToCircuit(batts *comparisons, c *[]*circuit) (exists bool) {

	b1 := batts.b1.c
	b2 := batts.b2.c

	if b1 == nil && b2 == nil {
		b := make([]*battery, 0)
		b = append(b, batts.b1, batts.b2)
		cir := &circuit{
			batteries: b,
		}
		*c = append(*c, cir)
		batts.b1.c = cir
		batts.b2.c = cir

		return
	}

	if b1 == b2 {
		return
	}

	if b1 != nil && b2 == nil {
		batts.b2.c = batts.b1.c
		b := batts.b1.c
		b.batteries = append(b.batteries, batts.b2)
		return
	}

	if b2 != nil && b1 == nil {
		batts.b1.c = batts.b2.c
		b := batts.b2.c
		b.batteries = append(b.batteries, batts.b1)
		return
	}

	if b2 != b1 && b1 != nil && b2 != nil {
		b := batts.b1.c
		b2 := batts.b2.c
		b.batteries = append(b.batteries, b2.batteries...)
		for i := range b2.batteries {
			b2.batteries[i].c = b
		}

		tempC := *c
		index := slices.Index(tempC, b2)
		tempC = slices.Delete(tempC, index, index+1)

		*c = tempC

		return
	}

	exists = true
	return

}

func partOne(batts []battery) {
	var distances []comparisons

	for r := range len(batts) {
		for i := range batts {
			if i >= r {
				continue
			}

			d := getDistance(batts[r], batts[i])
			c := comparisons{
				b1:       &batts[r],
				b2:       &batts[i],
				distance: d,
			}
			distances = append(distances, c)
		}
	}

	slices.SortFunc(distances, func(a, b comparisons) int {
		return cmp.Compare(a.distance, b.distance)
	})
	connections := 0
	circuits := []*circuit{}

	for i := range distances {
		if !addToCircuit(&distances[i], &circuits) {
			connections += 1
		}
		if connections == len(batts) {
			break
		}
	}

	var sums = make([]int, 0)
	var singleCircuits int = 0

	for i := range batts {
		if batts[i].c == nil {
			singleCircuits += 1
		}
	}

	for i := range circuits {
		total := len(circuits[i].batteries)
		sums = append(sums, total)
	}
	slices.Sort(sums)
	slices.Reverse(sums)
	sum := 1
	for i := range sums[:3] {

		sum *= sums[i]
	}
	fmt.Println("Part One=", sum)

}

func partTwo(batts []battery) {
	var distances []comparisons
	circuits := []*circuit{}

	for r := range len(batts) {
		for i := range batts {
			if i >= r {
				break
			}

			d := getDistance(batts[r], batts[i])
			c := comparisons{
				b1:       &batts[r],
				b2:       &batts[i],
				distance: d,
			}
			distances = append(distances, c)
		}
	}

	slices.SortFunc(distances, func(a, b comparisons) int {
		return cmp.Compare(a.distance, b.distance)
	})

	for i := range distances {
		addToCircuit(&distances[i], &circuits)

		if len(circuits) == 1 && len(circuits[0].batteries) == len(batts) {
			b1x, _, _ := splitString(distances[i].b1.xyz)
			b2x, _, _ := splitString(distances[i].b2.xyz)
			fmt.Println("Part Two=", b1x*b2x)
			break
		}
	}

}

func main() {
	// data := aoctools.LoadFile("./day08/sample.txt")
	data := aoctools.LoadFile("./day08/input.txt")
	battsOne := getBatts(data)
	battsTwo := getBatts(data)
	partOne(battsOne)
	partTwo(battsTwo)

}
