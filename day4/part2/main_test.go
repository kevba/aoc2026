package main

import (
	"aoc2026"
	"testing"
)

func TestSolve(t *testing.T) {
	input := aoc2026.ReadInputFile("../input_test_part2.txt")
	expected := 16
	answer := solve(input)
	if answer != expected {
		t.Errorf("answer %v is not equal to expected %v", answer, expected)
	}
}
