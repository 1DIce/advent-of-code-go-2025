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

	accessibleRolls := 0
	for y, line := range grid {
		for x, currentLocation := range line {
			_ = x
			_ = y
			_ = currentLocation
			if currentLocation != '@' {
				// no roll at this location
				continue
			}

			if isAccessible(grid, x, y) {
				accessibleRolls++
			}

		}
	}

	return accessibleRolls
}

func part2(input string) int {
	grid := parseInput(input)

	accessibleRolls := 0
	for {
		previousAccessibleRolls := accessibleRolls
		for y, line := range grid {
			for x, currentLocation := range line {
				_ = x
				_ = y
				_ = currentLocation
				if currentLocation != '@' {
					// no roll at this location
					continue
				}

				if isAccessible(grid, x, y) {
					grid[y][x] = '.' // mark roll as removed
					accessibleRolls++
				}

			}
		}

		if accessibleRolls == previousAccessibleRolls {
			// no change in accessible rolls this iteration, we're done
			break
		}
	}

	return accessibleRolls
}

type offset struct {
	dx int
	dy int
}

var offsets = [...]offset{
	{dx: -1, dy: 0},
	{dx: 1, dy: 0},
	{dx: 0, dy: -1},
	{dx: 0, dy: 1},
	{dx: 1, dy: 1},
	{dx: -1, dy: -1},
	{dx: 1, dy: -1},
	{dx: -1, dy: 1},
}

func isAccessible(grid [][]rune, x, y int) bool {
	neighbourRolls := 0
	for _, off := range offsets {
		nx := x + off.dx
		ny := y + off.dy
		if ny < 0 || ny >= len(grid) || nx < 0 || nx >= len(grid[ny]) {
			// check location is out of bounds
			continue
		}

		if grid[ny][nx] == '@' {
			// neighouring roll found next to roll
			neighbourRolls++
			if neighbourRolls >= 4 {
				break
			}
		}

	}

	if neighbourRolls < 4 {
		return true
	} else {
		return false
	}
}

func parseInput(input string) (ans [][]rune) {
	for line := range strings.SplitSeq(input, "\n") {
		if line == "" {
			continue
		}
		chars := []rune(line)
		ans = append(ans, chars)
	}
	return ans
}
