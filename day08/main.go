package main

import (
	_ "embed"
	"flag"
	"fmt"
	"slices"
	"strings"

	"github.com/samber/lo"

	"github.com/1Dice/advent-of-code-go-2025/internal/util"
)

//go:embed input.txt
var input string

func init() {
	// do this in init (not main) so test file has same input
	input = strings.TrimRight(input, "\n")
	if len(input) == 0 {
		panic("empty input.txt file")
	}
}

func main() {
	var part int
	flag.IntVar(&part, "part", 1, "part 1 or 2")
	flag.Parse()
	fmt.Println("Running part", part)

	if part == 1 {
		answer := part1(input, 999)
		fmt.Println("Output:", answer)
	} else {
		ans := part2(input)
		fmt.Println("Output:", ans)
	}
}

func part1(input string, maxConnectionsCreated int) int {
	points := parseInput(input)

	pointDistances := buildPointDistances(points)

	circuitMappings := map[util.Point3D]int{}
	circuitIdCounts := map[int]int{}
	nextGroupId := 0

	for _, p := range points {
		circuitMappings[p] = nextGroupId
		circuitIdCounts[nextGroupId] = 1
		nextGroupId++
	}

	for i := 0; i < maxConnectionsCreated; i++ {
		d := pointDistances[i]
		if d.dist == 0 {
			panic("zero distance found")
		}
		circuitIdA, okA := circuitMappings[d.a]
		circuitIdB, okB := circuitMappings[d.b]
		if okA && okB && circuitIdA != circuitIdB {
			// merge crcuits
			oldId := circuitIdB
			newId := circuitIdA
			for point, id := range circuitMappings {
				if id == oldId {
					circuitMappings[point] = newId
				}
			}

			circuitIdCounts[newId] += circuitIdCounts[oldId]
			delete(circuitIdCounts, oldId)
		} else if !okA || !okB {
			panic(fmt.Sprint("One point does have no circuit ID, should not happen", d.a, d.b))
		} else {
			fmt.Println("Both points already have the same circuit ID, skipping:", d.a, d.b)
		}
	}

	fmt.Println("Circuit mappings:", circuitMappings)

	circuitCountsOrdered := []ciruitIdCount{}
	for id, count := range circuitIdCounts {
		circuitCountsOrdered = append(circuitCountsOrdered, ciruitIdCount{id: id, count: count})
	}
	slices.SortFunc(circuitCountsOrdered, func(a, b ciruitIdCount) int {
		return b.count - a.count
	})

	fmt.Println("Circuit counts:", circuitCountsOrdered)

	result := lo.Reduce(circuitCountsOrdered[0:3], func(acc int, v ciruitIdCount, _ int) int {
		return acc * v.count
	}, 1)
	return result
}

func buildPointDistances(points []util.Point3D) []distance {
	pointDistances := []distance{}

	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {
			a := points[i]
			b := points[j]
			dist := util.Distance3D(a, b)

			pointDistances = append(pointDistances, distance{a: a, b: b, dist: dist})
		}
	}

	fmt.Println("Calculated distances:", len(pointDistances))

	slices.SortFunc(pointDistances, func(a, b distance) int {
		if a.dist-b.dist < 0 {
			return -1
		} else if a.dist-b.dist > 0 {
			return 1
		} else {
			return 0
		}
	})
	return pointDistances
}

func part2(input string) int {
	points := parseInput(input)

	pointDistances := buildPointDistances(points)

	circuitMappings := map[util.Point3D]int{}
	circuitIdCounts := map[int]int{}
	nextGroupId := 0

	for _, p := range points {
		circuitMappings[p] = nextGroupId
		circuitIdCounts[nextGroupId] = 1
		nextGroupId++
	}

	i := 0
	for ; len(circuitIdCounts) != 1; i++ {
		d := pointDistances[i]
		if d.dist == 0 {
			panic("zero distance found")
		}
		circuitIdA, okA := circuitMappings[d.a]
		circuitIdB, okB := circuitMappings[d.b]
		if okA && okB && circuitIdA != circuitIdB {
			// merge crcuits
			oldId := circuitIdB
			newId := circuitIdA
			for point, id := range circuitMappings {
				if id == oldId {
					circuitMappings[point] = newId
				}
			}

			circuitIdCounts[newId] += circuitIdCounts[oldId]
			delete(circuitIdCounts, oldId)
		} else if !okA || !okB {
			panic(fmt.Sprint("One point does have no circuit ID, should not happen", d.a, d.b))
		} else {
			fmt.Println("Both points already have the same circuit ID, skipping:", d.a, d.b)
		}
	}

	return pointDistances[i-1].a.X * pointDistances[i-1].b.X

}

type ciruitIdCount struct {
	id    int
	count int
}

type distance struct {
	a, b util.Point3D
	dist float64
}

func parseInput(input string) (ans []util.Point3D) {
	for line := range strings.SplitSeq(input, "\n") {
		if line == "" {
			continue
		}

		point := util.Point3D{}
		numStr := strings.Split(line, ",")
		point.X = util.ToInt(numStr[0])
		point.Y = util.ToInt(numStr[1])
		point.Z = util.ToInt(numStr[2])

		ans = append(ans, point)
	}
	return ans
}
