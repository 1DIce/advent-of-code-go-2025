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
	redTiles := parseInput(input)

	redTileAreas := redTileAreasSorted(redTiles)

	fmt.Println("Smallest tile areas:", redTileAreas[:10])

	return int(redTileAreas[0].area)
}

func redTileAreasSorted(redTiles []util.Point2D) []tileArea {
	redTileAreas := []tileArea{}
	for i := 0; i < len(redTiles); i++ {
		for j := i + 1; j < len(redTiles); j++ {
			corner1 := redTiles[i]
			corner2 := redTiles[j]
			if corner1.X == corner2.X || corner1.Y == corner2.Y {
				// corners are not opposite of each other
				continue
			}

			area := util.AreaSquare(corner1, corner2)
			redTileAreas = append(redTileAreas, tileArea{
				corner1: corner1,
				corner2: corner2,
				area:    area,
			})
		}
	}

	slices.SortFunc(redTileAreas, func(a, b tileArea) int {
		if a.area > b.area {
			return -1
		} else if a.area < b.area {
			return 1
		}
		return 0
	})
	return redTileAreas
}

func part2(input string) int {
	redTiles := parseInput(input)

	greenTileEdges := []edge{}
	for i := 1; i < len(redTiles); i++ {
		prevRedTile := redTiles[i-1]
		currRedTile := redTiles[i]

		greenTileEdges = append(greenTileEdges, edge{start: prevRedTile, end: currRedTile})
	}
	// add the last closing edge
	greenTileEdges = append(greenTileEdges, edge{start: redTiles[len(redTiles)-1], end: redTiles[0]})

	redTileAreas := redTileAreasSorted(redTiles)

	fmt.Println("red tile areas:", len(redTileAreas))

	validTileAreaIndex := -1
	for i, redTileArea := range redTileAreas {
		corner1 := redTileArea.corner1
		corner2 := redTileArea.corner2

		if !crossesEdge(corner1, corner2, greenTileEdges) {
			fmt.Println("Found valid tile area:", redTileArea)
			validTileAreaIndex = i
			break
		}
	}

	return int(redTileAreas[validTileAreaIndex].area)
}

func crossesEdge(corner util.Point2D, oppositeCorner util.Point2D, edeges []edge) bool {
	for _, e := range edeges {
		rectangleMinX := util.MinInt(corner.X, oppositeCorner.X)
		rectangleMaxX := util.MaxInt(corner.X, oppositeCorner.X)
		rectangleMinY := util.MinInt(corner.Y, oppositeCorner.Y)
		rectangleMaxY := util.MaxInt(corner.Y, oppositeCorner.Y)

		edgeMinX := util.MinInt(e.start.X, e.end.X)
		edgeMaxX := util.MaxInt(e.start.X, e.end.X)
		edgeMinY := util.MinInt(e.start.Y, e.end.Y)
		edgeMaxY := util.MaxInt(e.start.Y, e.end.Y)

		// check if rectangle crosses over the edge. It is ok if it just touches the edge
		if rectangleMinX < edgeMaxX && rectangleMaxX > edgeMinX && rectangleMinY < edgeMaxY && rectangleMaxY > edgeMinY {
			return true
		}
	}
	return false
}

type tileArea struct {
	corner1 util.Point2D
	corner2 util.Point2D
	area    float64
}

type edge struct {
	start util.Point2D
	end   util.Point2D
}

func parseInput(input string) (redTiles []util.Point2D) {
	for line := range strings.SplitSeq(input, "\n") {
		if line == "" {
			continue
		}
		coords := strings.SplitN(line, ",", 2)
		point := util.Point2D{X: util.ToInt(coords[0]), Y: util.ToInt(coords[1])}
		redTiles = append(redTiles, point)
	}
	return redTiles
}
