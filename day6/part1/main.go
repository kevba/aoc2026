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

var lights = map[int][]int{}

func solve(lines []string) int {

	for _, line := range lines {
		parts := strings.Split(line, "-")
		light := aoc2026.Atoi(parts[0])
		connections := strings.SplitSeq(parts[1], ",")

		for conn := range connections {
			lights[light] = append(lights[light], aoc2026.Atoi(conn))
		}
	}

	start := 0
	for _, l := range lights {
		if len(l) == 2 {
			start = l[0]
		}
	}

	travel(start)
	fmt.Println(visited)

	mostVisited := 0
	visitCount := 0

	for light, count := range lightCount {
		if count > visitCount {
			visitCount = count
			mostVisited = light
		}
	}

	return mostVisited
}

var lightCount = map[int]int{}
var visited = map[string]bool{}

func travel(light int) {
	lightCount[light]++
	connections := lights[light]
	fmt.Println("Traveling from light:", lights, "to connections:", connections)
	for _, conn := range connections {

		key := fmt.Sprintf("%d-%d", light, conn)
		if !visited[key] {
			visited[key] = true
			travel(conn)
		}
	}
}

// func toGrid(lights map[int][]int) [][]int {
// 	gridSize := int(math.Sqrt(float64(len(lights))))

// 	grid := make([][]int, gridSize)
// 	for i := range grid {
// 		grid[i] = make([]int, gridSize)
// 	}

// }
