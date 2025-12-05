package main

import (
	_ "embed"
	"flag"
	"fmt"
	"slices"
	"strings"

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
		answer := part1(input)
		fmt.Println("Output:", answer)
	} else {
		ans := part2(input)
		fmt.Println("Output:", ans)
	}
}

func part1(input string) int {
	freshRanges, ingredients := parseInput(input)

	fmt.Println("Fresh ranges count:", len(freshRanges))
	fmt.Println("Ingredients count:", len(ingredients))

	freshCount := 0
	for _, ingredient := range ingredients {
		fmt.Println("Checking ingredient:", ingredient)

		for _, r := range freshRanges {
			if ingredient >= r.Start && ingredient <= r.End {
				freshCount++
				break
			}
		}
	}

	return freshCount
}

func part2(input string) int {
	freshRanges, _ := parseInput(input)

	fmt.Println("Fresh ranges count:", len(freshRanges))

	slices.SortFunc(freshRanges, func(a, b Range) int {
		return a.Start - b.Start
	})

	fmt.Println("Sorted fresh ranges:", freshRanges)

	currentIndex := 0
	for currentIndex < len(freshRanges) {
		currentRange := freshRanges[currentIndex]
		nextIndex := currentIndex + 1
		if nextIndex >= len(freshRanges) {
			fmt.Println("No more ranges to merge")
			break
		}
		nextRange := freshRanges[nextIndex]

		if currentRange.Start > nextRange.Start {
			panic("unexpected order")
		}
		if currentRange.End >= nextRange.Start {
			fmt.Println("Merging ranges:", currentRange, "and", nextRange)
			mergedRange := Range{
				Start: currentRange.Start,
				End:   util.MaxInt(currentRange.End, nextRange.End),
			}
			freshRanges[currentIndex] = mergedRange

			// remove next
			freshRanges = append(freshRanges[:nextIndex], freshRanges[nextIndex+1:]...)
		} else {
			currentIndex++
		}
	}

	fmt.Println("Merged fresh ranges count:", len(freshRanges))

	freshIngredients := 0
	for _, r := range freshRanges {
		freshIngredients += (r.End - r.Start + 1)
	}

	return freshIngredients
}

type Range struct {
	Start int
	End   int
}

func parseInput(input string) (freshRanges []Range, ingredients []int) {
	freshRangesDone := false
	for line := range strings.SplitSeq(input, "\n") {

		if line == "" {
			freshRangesDone = true
			continue
		}

		if freshRangesDone {
			ingredients = append(ingredients, util.ToInt(line))
			continue
		} else {
			parts := strings.SplitN(line, "-", 2)
			start := util.ToInt(parts[0])
			end := util.ToInt(parts[1])
			freshRanges = append(freshRanges, Range{Start: start, End: end})
		}
	}
	return freshRanges, ingredients
}
