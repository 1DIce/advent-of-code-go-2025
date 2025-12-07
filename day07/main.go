package main

import (
	_ "embed"
	"flag"
	"fmt"
	"strings"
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
	grid := parseInput(input)

	lightSplits := 0

	for y, row := range grid {
		if y == 0 || y == len(grid)-1 {
			continue
		}

		for x, value := range row {
			if value == '.' && (grid[y-1][x] == '|' || grid[y-1][x] == 'S') {
				grid[y][x] = '|'
			} else if value == '^' && grid[y-1][x] == '|' {
				grid[y][x-1] = '|'
				grid[y][x+1] = '|'
				lightSplits++
			}
		}
	}

	return lightSplits
}

func part2(input string) int {
	grid := parseInput(input)

	startX := 0
	startY := 0
	for x, value := range grid[0] {
		if value == 'S' {
			startX = x
			break
		}
	}
	cache := make(map[Point]int)
	timelines := part2Progress(grid, Point{Y: startY, X: startX}, cache) + 1 // +1 for the original timeline
	return timelines

}

type Point struct {
	Y int
	X int
}

func part2Progress(grid [][]rune, point Point, cache map[Point]int) int {
	cachedTimeline, exists := cache[point]
	if exists {
		return cachedTimeline
	}

	y := point.Y
	x := point.X
	for y < len(grid)-1 && grid[y+1][x] != '^' {
		y++
	}

	if y >= len(grid)-1 {
		return 0
	}

	if grid[y+1][x] != '^' {
		panic("expected a split at this position")
	}

	timelines := 1
	fmt.Println("Split at:", y, x)
	timelines += part2Progress(grid, Point{Y: y + 1, X: x - 1}, cache)
	timelines += part2Progress(grid, Point{Y: y + 1, X: x + 1}, cache)

	cache[point] = timelines
	return timelines
}

func parseInput(input string) (ans [][]rune) {
	for line := range strings.SplitSeq(input, "\n") {
		if line == "" {
			continue
		}
		chars := []rune{}
		for char := range strings.SplitSeq(line, "") {
			chars = append(chars, rune(char[0]))
		}
		ans = append(ans, chars)
	}
	return ans
}
