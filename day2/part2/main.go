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
	instructions := []rune(lines[0])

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
	totalIterations := len(instructions)
	for i := 0; i < totalIterations; i++ {
		bestDistance := 0
		bestIndex := -1
		var bestMove rune

		for i, move := range instructions {
			distance := precalculated[current][move]

			if distance > bestDistance {
				bestDistance = distance
				bestMove = move
				bestIndex = i
			}
		}

		instructions = append(instructions[:bestIndex], instructions[bestIndex+1:]...)
		total += precalculated[current][bestMove]
		current = bestMove
	}

	return total
}

type idCount struct {
	id    int
	count int
}
