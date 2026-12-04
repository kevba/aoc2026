package main

import (
	"aoc2026"
	"testing"
)

func TestSolve(t *testing.T) {
	input := aoc2026.GetTestInput()
	testCases := []struct {
		input    []string
		expected int
	}{
		{input: input, expected: 5},
		{input: []string{
			"#..#",
			".##.",
			".##.",
			"#..#",
		}, expected: 2},
		{input: []string{
			"#...#..",
			".......",
			"..#...#",
			".......",
			"#...#..",
			".......",
			"..#...#",
		}, expected: 2},
		{input: []string{
			"#####",
			"#####",
			"#####",
			"#####",
			"#####",
		}, expected: 30},
		{input: []string{
			"#.#.#",
			".....",
			"#.#.#",
			".....",
			"#.#.#",
		}, expected: 5},
	}
	for _, tc := range testCases {
		answer := solve(tc.input)
		if answer != tc.expected {
			t.Errorf("answer %v is not equal to solution %v", answer, tc.expected)
		}
	}
}
