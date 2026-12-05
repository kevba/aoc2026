package main

import (
	"aoc2026"
	"testing"
)

func TestSolve(t *testing.T) {
	input := aoc2026.GetTestInput()
	expected := 16
	answer := solve(input)
	if answer != expected {
		t.Errorf("answer %v is not equal to expected %v", answer, expected)
	}
}

func TestCreateSequence(t *testing.T) {
	tests := []struct {
		input          []rune
		expectedLength int
	}{
		{[]rune("rgbrgbrgbr"), 3},
		{[]rune("?rv"), 2},
		{[]rune("o??v???y"), 5},
		{[]rune("??bg?v??"), 4},
		{[]rune("??b?????"), 1},
		{[]rune("???"), 1},
	}

	for _, test := range tests {
		s, _ := createSequence(test.input, []rune{})
		if len(s) != test.expectedLength {
			t.Errorf("answer %v is not equal to expected %v", len(s), test.expectedLength)
		}
	}
}
