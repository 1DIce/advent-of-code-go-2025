package util

import "math"

func MaxInt(a, b int) int {
	if a > b {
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

type Point3D struct {
	X, Y, Z int
}

func Distance3D(a, b Point3D) float64 {
	return math.Sqrt(float64(a.X-b.X)*float64(a.X-b.X)) + (float64(a.Y-b.Y)*float64(a.Y-b.Y) + (float64(a.Z-b.Z) * float64(a.Z-b.Z)))
}
