package main

import (
	"aoc2026"
	"fmt"
	"strings"
)

func main() {
	timer := aoc2026.Time()
	defer timer()

	input := aoc2026.GetInput()
	answer := solve(input)
	fmt.Println(answer)
}

func solve(lines []string) int {
	total := 0

	l := strings.Join(lines, "")
	barcode := []rune(l)
	sequence, _ := createSequence(barcode, []sequenceCode{})

	total += len(sequence)

	return total
}

func createSequence(barcode []rune, sequence []sequenceCode) ([]sequenceCode, bool) {
	sc := barcode[len(sequence)]
	sequence = append(sequence, sequenceCode{value: sc})

	if matchSequence(barcode, sequence) {
		return sequence, true
	}

	return createSequence(barcode, sequence)
}

var matchSequence = func(barcode []rune, sequence []sequenceCode) bool {
	local := make([]sequenceCode, len(sequence))
	copy(local, sequence)

	for i, c := range barcode {
		si := i % len(local)
		s := &local[si]

		if s.value == '?' && c != '?' {
			s.value = c
		}

		if c != s.value && c != '?' {
			return false
		}
	}
	return true
}

type sequenceCode struct {
	value rune
}

func (s sequenceCode) String() string {
	return string(s.value)
}
