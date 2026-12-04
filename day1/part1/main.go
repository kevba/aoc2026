package main

import (
	"aoc2026"
	"fmt"
	"slices"
)

func main() {
	timer := aoc2026.Time()
	defer timer()

	input := aoc2026.GetInput()
	answer := solve(input)
	fmt.Println(answer)
}

func solve(lines []string) int {
	counts := make(map[int]int)
	ids := aoc2026.AtoiSlice(lines)

	for _, l := range ids {
		counts[l] += 1
	}

	idsWithCounts := make([]idCount, 0, len(counts))
	for id, count := range counts {
		idsWithCounts = append(idsWithCounts, idCount{id: id, count: count})
	}

	slices.SortFunc(idsWithCounts, func(a, b idCount) int {
		return b.count - a.count
	})

	result := 1
	for _, c := range idsWithCounts[:3] {
		result *= c.id
	}

	return result
}

type idCount struct {
	id    int
	count int
}
