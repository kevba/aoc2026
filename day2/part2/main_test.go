package main

import (
	"testing"
)

func TestSolve(t *testing.T) {

	testCases := []struct {
		input    []string
		expected int
	}{
		{input: []string{"rybryb"}, expected: 32},
		{input: []string{"vrvbvg"}, expected: 33},
		{input: []string{"groovyyoyo"}, expected: 55},
		{input: []string{"roygbvroygbvroygbv"}, expected: 103},
	}

	for _, tc := range testCases {
		answer := solve(tc.input)
		if answer != tc.expected {
			t.Errorf("answer %v is not equal to solution %v", answer, tc.expected)
		}
	}
}
