package main

import (
	_ "embed"
	"flag"
	"fmt"
	"strconv"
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
	ranges := parseInput(input)

	invalidIdSum := 0

	for _, r := range ranges {

		if r.first >= r.last {
			panic("invalid range")
		}

		for id := r.first; id <= r.last; id++ {
			idDigites := strconv.Itoa(id)
			if idDigites[0] == '0' {
				panic(fmt.Sprintf("leading zero: %d", id))
			}

			if len(idDigites)%2 != 0 {
				// must be even number of digits
				continue
			}

			if idDigites[0:len(idDigites)/2] == idDigites[len(idDigites)/2:] {
				fmt.Printf("Found invalid id %d\n", id)
				invalidIdSum += id
			}

		}
	}

	return invalidIdSum
}

func part2(input string) int {
	ranges := parseInput(input)

	invalidIdSum := 0

	for _, r := range ranges {

		if r.first >= r.last {
			panic("invalid range")
		}

		for id := r.first; id <= r.last; id++ {
			idDigites := strconv.Itoa(id)
			if idDigites[0] == '0' {
				panic(fmt.Sprintf("leading zero: %d", id))
			}

			if len(idDigites) < 2 {
				// must have at least 2 digits
				continue
			}

			for i := 1; i <= len(idDigites)/2; i++ {
				test := idDigites[0:i]
				repeat := len(idDigites) / i
				built := strings.Repeat(test, repeat)
				if built == idDigites {
					fmt.Printf("Found invalid id %d\n", id)
					invalidIdSum += id
					break
				}
			}

		}
	}

	return invalidIdSum
}

type idRanges struct {
	first int
	last  int
}

func parseInput(input string) (ans []idRanges) {
	for line := range strings.SplitSeq(input, ",") {
		ranges := strings.SplitN(line, "-", 2)

		ans = append(ans, idRanges{first: util.ToInt(ranges[0]), last: util.ToInt(ranges[1])})
	}
	return ans
}
