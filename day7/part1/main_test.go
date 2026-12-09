package main

import (
	"aoc2026"
	"testing"
)

func TestSolve(t *testing.T) {
	input := aoc2026.GetTestInput()
	solution := "10185,13797"

	answer := solve(input)
	if answer != solution {
		t.Errorf("answer %v is not equal to solution %v", answer, solution)
	}
}
