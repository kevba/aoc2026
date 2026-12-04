package main

import (
	"testing"
)

func TestSolve(t *testing.T) {
	// input := aoc2026.GetTestInput()
	testCases := []struct {
		input    []string
		expected int
	}{
		// {input: input, expected: 5},
		{input: []string{
			"##",
			"##",
		}, expected: 1},
		{input: []string{
			".#...",
			"....#",
			".....",
			"#....",
			"...#.",
		}, expected: 1},
		{input: []string{
			"....#..",
			".......",
			"#......",
			".......",
			"......#",
			".......",
			"..#....",
		}, expected: 1},
		{input: []string{
			"#..#..#",
			".......",
			".......",
			"#..#..#",
			".......",
			".......",
			"#..#..#",
		}, expected: 6},
		{input: []string{
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
		}, expected: 196},
	}
	for _, tc := range testCases {
		answer := solve(tc.input)
		if answer != tc.expected {
			t.Errorf("answer %v is not equal to solution %v", answer, tc.expected)
		}
	}
}
