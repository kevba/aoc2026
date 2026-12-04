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

const waypoints = "roygbv"

func solve(lines []string) int {
	instructions := lines[0]

	precalculated := make(map[rune]map[rune]int)
	for i, w := range waypoints {
		precalculated[rune(w)] = make(map[rune]int)
		for i2, w2 := range waypoints {
			if i == i2 {
				precalculated[rune(w)][rune(w2)] = len(waypoints)
				continue
			}

			distance := i2 - i
			if i2 < i {
				distance += len(waypoints)
			}

			precalculated[rune(w)][rune(w2)] = distance
		}
	}

	total := 0
	current := 'r'
	for _, move := range instructions {
		total += precalculated[current][move]
		current = move
	}

	return total
}

type idCount struct {
	id    int
	count int
}
