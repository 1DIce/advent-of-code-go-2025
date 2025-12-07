package main

import (
	_ "embed"
	"flag"
	"fmt"
	"strings"

	"github.com/1Dice/advent-of-code-go-2025/internal/util"
	lo "github.com/samber/lo"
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
	problems := parseInput(input)
	totalSum := 0
	for _, problem := range problems {
		totalSum += evaluteProblem(problem)
	}

	return totalSum
}

func part2(input string) int {

	problems := parseInput(input)

	// convert problems to right to left number columns
	for i, problem := range problems {
		longestNumberLength := 0
		numberStrings := make([]string, 0)
		for _, number := range problem.numbers {
			numberStr := fmt.Sprintf("%d", number)
			if len(numberStr) > longestNumberLength {
				longestNumberLength = len(numberStr)
			}
			numberStrings = append(numberStrings, numberStr)
		}

		updatedNumbers := make([]int, 0)

		for digitIndex := longestNumberLength - 1; digitIndex >= 0; digitIndex-- {
			numberRightToLeft := ""
			for _, numberColumn := range numberStrings {

				if len(numberColumn) > digitIndex {
					digitChar := numberColumn[digitIndex]
					numberRightToLeft += string(digitChar)
				}
			}
			updatedNumbers = append(updatedNumbers, util.ToInt(numberRightToLeft))

		}
		problems[i].numbers = updatedNumbers
	}

	fmt.Println("Converted problems:", problems)

	totalSum := 0
	for _, problem := range problems {
		totalSum += evaluteProblem(problem)
	}

	return totalSum
}

type problem struct {
	numbers  []int
	operator rune
}

func evaluteProblem(problem problem) int {
	problemResult := 0
	if problem.operator == '*' {
		problemResult = lo.Reduce(problem.numbers, func(acc int, n int, _ int) int {
			return acc * n
		}, 1)
	} else if problem.operator == '+' {
		problemResult = lo.Reduce(problem.numbers, func(acc int, n int, _ int) int {
			return acc + n
		}, 0)
	} else {
		panic("unknown operator")
	}
	return problemResult
}

func parseInput(input string) (problems []problem) {
	lines := strings.Split(input, "\n")

	lines = lo.FilterMap(lines, func(s string, _ int) (string, bool) {
		trimmed := strings.TrimSpace(s)
		if trimmed == "" {
			return "", false
		}
		return trimmed, true
	})

	fmt.Println("lines len:", len(lines))

	problems = make([]problem, 0)
	for i := 0; i < len(strings.Fields(lines[0])); i++ {
		problems = append(problems, problem{})
	}

	fmt.Println("problems len:", len(problems))
	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line[0] == '*' || line[0] == '+' {
			// operator
			operators := strings.Fields(line)
			for x, operator := range operators {
				problems[x].operator = []rune(operator)[0]
			}
		} else {
			// numbers
			numbers := strings.Fields(line)
			for x, number := range numbers {
				problems[x].numbers = append(problems[x].numbers, util.ToInt(number))
			}

		}
	}
	return problems
}
func parseInputPart2(input string) (problems []problem) {
	lines := strings.Split(input, "\n")

	lines = lo.Filter(lines, func(s string, _ int) bool {
		trimmed := strings.TrimSpace(s)
		return trimmed == ""
	})

	fmt.Println("lines len:", len(lines))

	problems = make([]problem, 0)
	for i := 0; i < len(strings.Fields(lines[0])); i++ {
		problems = append(problems, problem{})
	}

	fmt.Println("problems len:", len(problems))
	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line[0] == '*' || line[0] == '+' {
			// operator
			operators := strings.Fields(line)
			for x, operator := range operators {
				problems[x].operator = []rune(operator)[0]
			}
		} else {
			// numbers
			numbers := strings.Fields(line)
			for x, number := range numbers {
				problems[x].numbers = append(problems[x].numbers, util.ToInt(number))
			}

		}
	}
	return problems
}
