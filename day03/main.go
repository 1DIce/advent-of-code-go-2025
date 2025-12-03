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
	batteryBanks := parseInput(input)
	joltageSum := 0
	for _, bank := range batteryBanks {
		if len(bank) == 1 {
			panic("invalid bank length 1")
		}

		firstJoltage := max(bank, 0, len(bank)-1)
		secondJoltage := max(bank, firstJoltage.index+1, len(bank))
		bankJoltage := firstJoltage.value*10 + secondJoltage.value
		fmt.Printf("Bank: %v, First: %v at %d, Second: %v at %d, BankJoltage: %d\n",
			bank, firstJoltage.value, firstJoltage.index, secondJoltage.value, secondJoltage.index, bankJoltage)
		joltageSum += bankJoltage

	}

	return joltageSum
}

func part2(input string) int {
	batteryBanks := parseInput(input)
	joltageSum := 0
	for _, bank := range batteryBanks {
		if len(bank) == 1 {
			panic("invalid bank length 1")
		}

		bankJoltageStr := ""
		nextStartIndex := 0
		for i := 11; i >= 0; i-- {
			joltage := max(bank, nextStartIndex, len(bank)-i)
			nextStartIndex = joltage.index + 1
			bankJoltageStr += fmt.Sprintf("%d", joltage.value)
		}

		bankJoltage := util.ToInt(bankJoltageStr)
		fmt.Printf("Bank: %v, BankJoltage: %d\n", bank, bankJoltage)
		joltageSum += bankJoltage

	}

	return joltageSum
}

type maxResult struct {
	index int
	value int
}

func max(bank []int, startIndex int, untilIndex int) maxResult {
	maxVal := -1
	maxIdx := -1
	for idx, val := range bank[startIndex:untilIndex] {
		if val > maxVal {
			maxVal = val
			maxIdx = idx
		}
		if maxVal == 9 {
			// 9 is the max possible, no need to continue
			break
		}
	}
	return maxResult{index: startIndex + maxIdx, value: maxVal}
}

func parseInput(input string) (ans [][]int) {
	for line := range strings.SplitSeq(input, "\n") {
		if line == "" {
			continue
		}
		bank := []int{}
		for char := range strings.SplitSeq(line, "") {
			bank = append(bank, util.ToInt(char))
		}
		ans = append(ans, bank)
	}
	return ans
}
