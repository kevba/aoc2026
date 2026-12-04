package main

import (
	"aoc2026"
	"fmt"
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

	for yCur, line := range lines {
		for xCur, c := range line {
			if c == '#' {
				offsets := []int{}
				for n, next := range line[xCur+1:] {
					if next == '#' {
						offsets = append(offsets, n+1)
					}
				}

				for _, offset := range offsets {
					if offset+yCur >= len(lines) || offset+xCur >= len(lines[0]) {
						continue
					}

					v1 := lines[offset+yCur][xCur]
					v2 := lines[offset+yCur][offset+xCur]
					if v1 == '#' && v2 == '#' {
						total++
					}
				}
			}
		}

	}

	return total
}

type idCount struct {
	id    int
	count int
}
