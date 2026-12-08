package main

import (
	"aoc2026"
	"fmt"
	"slices"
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
			connect := aoc2026.Atoi(conn)
			lights[light] = append(lights[light], connect)
			lights[connect] = append(lights[connect], light)
		}
	}

	total := 0
	corners := []Corner{}

	for light, conns := range lights {
		if len(conns) == 2 {
			corners = append(corners, Corner{
				light:   light,
				parents: []int{},
			})
		}
	}
	corners = corners[:2]

	for {
		newCorners := []Corner{}

		for _, corner := range corners {
			newCorner := getCorner(corner)
			newCorners = append(newCorners, newCorner)
		}

		corners = newCorners
		if corners[0].light == corners[1].light {
			total = corners[0].light
			break
		}
	}

	return total
}

func getCorner(corner Corner) Corner {
	connectionCounter := map[int]int{}
	newParents := []int{}

	for _, c := range lights[corner.light] {
		if slices.Index(corner.parents, c) > -1 {
			continue
		}

		newParents = append(newParents, c)
		for _, cc := range lights[c] {
			connectionCounter[cc]++
		}
	}

	for c, count := range connectionCounter {
		if count == 2 && c != corner.light {
			return Corner{light: c, parents: newParents}
		}
	}

	return Corner{light: -1, parents: []int{}}
}

type Corner struct {
	light   int
	parents []int
}
