package main

import (
	"aoc2026"
	"fmt"
	"sort"
)

func main() {
	timer := aoc2026.Time()
	defer timer()

	input := aoc2026.GetInput()
	answer := solve(input)
	fmt.Println(answer)
}

var codeOptions = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func solve(lines []string) int {
	total := 0

	for _, l := range lines {
		barcode := []rune(l)
		sequence, _ := createSequence(barcode, []rune{})

		total += len(sequence)
	}

	return total
}

func createSequence(barcode []rune, sequence []rune) ([]rune, bool) {
	if len(sequence) == len(barcode) {
		return sequence, matchSequence(barcode, sequence)
	}

	if len(sequence) > 0 && matchSequence(barcode, sequence) {
		return sequence, true
	}

	sc := barcode[len(sequence)]
	if sc != '?' {
		newSequence := append(sequence, sc)
		if matchSequence(barcode, newSequence) {
			return newSequence, true
		}

		return createSequence(barcode, newSequence)
	}

	sequences := [][]rune{}

	for _, option := range codeOptions {
		newSequence := append(sequence, option)
		seq, ok := createSequence(barcode, newSequence)
		// Optimize by breaking early if we find a sequence of minimal length
		if ok {
			sequences = append(sequences, seq)
		}
	}

	sort.Slice(sequences, func(i, j int) bool {
		return len(sequences[i]) < len(sequences[j])
	})

	return sequences[0], true

}

var matchSequence = func(barcode, sequence []rune) bool {
	for i, c := range barcode {
		si := i % len(sequence)
		s := rune(sequence[si])

		if c == '?' {
			continue
		}

		if c != s {
			return false
		}
	}
	return true
}
