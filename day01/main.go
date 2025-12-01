package main

import (
	_ "embed"
	"flag"
	"fmt"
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
	commands := parseInput(input)

	dialPos := 50
	zeroCount := 0

	for _, command := range commands {
		for step := 0; step < command.steps; step++ {
			switch command.dir {
			case Left:
				dialPos--
			case Right:
				dialPos++
			default:
				panic("invalid direction")
			}
			if dialPos < 0 {
				dialPos = 99
			} else if dialPos >= 100 {
				dialPos = 0
			}

		}

		if dialPos == 0 {
			zeroCount++
		}
	}

	return zeroCount
}

func part2(input string) int {
	commands := parseInput(input)

	dialPos := 50
	zeroCount := 0

	for _, command := range commands {
		for step := 0; step < command.steps; step++ {
			switch command.dir {
			case Left:
				dialPos--
			case Right:
				dialPos++
			default:
				panic("invalid direction")
			}
			if dialPos < 0 {
				dialPos = 99
			} else if dialPos >= 100 {
				dialPos = 0
			}

			if dialPos == 0 {
				zeroCount++
			}
		}
	}

	return zeroCount
}

type direction int

const (
	Left direction = iota
	Right
)

type command struct {
	dir   direction
	steps int
}

func parseInput(input string) (ans []command) {
	for line := range strings.SplitSeq(input, "\n") {
		line := strings.TrimSpace(line)
		if len(line) == 0 {
			continue
		}

		var dir direction
		switch line[0] {
		case 'L':
			dir = Left
		case 'R':
			dir = Right
		default:
			panic("invalid direction")
		}

		ans = append(ans, command{dir, util.ToInt(line[1:])})
	}
	return ans
}
