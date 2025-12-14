package util

import "math"

type Point3D struct {
	X, Y, Z int
}

type Point2D struct {
	X, Y int
}

func MaxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func MinInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func Abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func Distance3D(a, b Point3D) float64 {
	return math.Sqrt(float64(a.X-b.X)*float64(a.X-b.X)) + (float64(a.Y-b.Y)*float64(a.Y-b.Y) + (float64(a.Z-b.Z) * float64(a.Z-b.Z)))
}

func AreaSquare(corner Point2D, oppositeCorner Point2D) float64 {
	// add + 1 because both corners are inclusive
	width := Abs(oppositeCorner.X-corner.X) + 1
	height := Abs(oppositeCorner.Y-corner.Y) + 1
	return float64(width * height)
}
