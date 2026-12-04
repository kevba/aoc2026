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
	coords := []struct{ x, y int }{}
	for y, line := range lines {
		for x, c := range line {
			if c == '#' {
				coords = append(coords, Coord{x, y})
			}
		}
	}

	maxY := len(lines) - 1
	maxX := len(lines[0]) - 1

	for i, point1 := range coords[:len(coords)-1] {
		for _, point2 := range coords[i+1:] {
			dX := point2.x - point1.x
			dY := point2.y - point1.y

			point3 := Coord{point1.x - dY, point1.y + dX}
			point4 := Coord{point2.x - dY, point2.y + dX}

			if 0 > point3.x || point3.x > maxX || 0 > point3.y || point3.y > maxY || 0 > point4.x || point4.x > maxX || 0 > point4.y || point4.y > maxY {
				continue
			}

			if point3.y < point1.y || (point3.y == point1.y && point3.x < point1.x) {
				continue
			}

			if lines[point3.y][point3.x] == '#' {
				if lines[point4.y][point4.x] == '#' {
					total++
				}
			}

		}
	}

	return total
}

type Coord struct {
	x int
	y int
}
