package main

import (
	"testing"
)

var example = `
L68
L30
R48
L5
R60
L55
L1
L99
R14
L82
`

func Test_part1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name:  "example",
			input: example,
			want:  3,
		},
		{
			name:  "actual",
			input: input,
			want:  1064,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part1(tt.input); got != tt.want {
				t.Errorf("part1() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_part2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name:  "example",
			input: example,
			want:  6,
		},
		{
			name:  "R1001",
			input: `R1001`,
			want:  10,
		},
		{
			name:  "R1050",
			input: `R1050`,
			want:  11,
		},
		{
			name: "L50-R1050",
			input: `
			L50
			R1000
			`,
			want: 11,
		},
		{
			name:  "L1050",
			input: `L1050`,
			want:  11,
		},
		{
			name:  "L1000",
			input: `L1000`,
			want:  10,
		},
		{
			name:  "actual",
			input: input,
			want:  6122,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(tt.input); got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}
