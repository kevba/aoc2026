package main

import (
	"aoc2026"
	"testing"
)

func TestSolve(t *testing.T) {
	input := aoc2026.GetTestInput()
	expected := 35332647
	answer := solve(input)
	if answer != expected {
		t.Errorf("answer %v is not equal to expected %v", answer, expected)
	}
}
