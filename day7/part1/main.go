package main

import (
	"aoc2026"
	"fmt"
	"regexp"
	"strings"
)

func main() {
	timer := aoc2026.Time()
	defer timer()

	input := aoc2026.GetInput()
	answer := solve(input)
	fmt.Println(answer)
}

func solve(lines []string) string {
	instructions := map[string]string{}

	for _, line := range lines {
		instructionParts := strings.SplitN(line, " ", 2)
		instructions[instructionParts[0]] = instructionParts[1]
	}

	x, y := getCoords(instructions, "SHOVEL", 0, 0)

	result := fmt.Sprintf("%v,%v", x, y)
	return result
}

func getCoords(instructions map[string]string, id string, x, y int) (int, int) {
	current := instructions[id]

	ok, x, y := getAt(current)
	if ok {
		return x, y
	}

	ok, dx, dy, fromID := getFrom(current)
	if ok {
		nx, ny := getCoords(instructions, fromID, x+dx, y+dy)
		return nx + dx, ny + dy
	}

	ok, id1, id2 := getBetween(current)
	if ok {
		x1, y1 := getCoords(instructions, id1, x, y)
		x2, y2 := getCoords(instructions, id2, x, y)
		return (x1 + x2) / 2, (y1 + y2) / 2
	}

	return x, y

}

type idCount struct {
	id    int
	count int
}

func getBetween(instruction string) (bool, string, string) {
	r := regexp.MustCompile(`is between ([A-Z]*) and ([A-Z]*)`)
	matches := r.FindStringSubmatch(instruction)
	if len(matches) != 3 {
		return false, "", ""
	}
	return true, matches[1], matches[2]
}

func getAt(instruction string) (bool, int, int) {
	r := regexp.MustCompile(`is at ([0-9]*),([0-9]*)`)
	matches := r.FindStringSubmatch(instruction)
	if len(matches) != 3 {
		return false, 0, 0
	}
	x := aoc2026.Atoi(matches[1])
	y := aoc2026.Atoi(matches[2])
	return true, x, y
}

func getFrom(instruction string) (bool, int, int, string) {
	r := regexp.MustCompile(`is ([+-][0-9]*),([+-][0-9]*) from ([A-Z]*)`)
	matches := r.FindStringSubmatch(instruction)
	if len(matches) != 4 {
		return false, 0, 0, ""
	}
	x := aoc2026.Atoi(matches[1])
	y := aoc2026.Atoi(matches[2])
	return true, x, y, matches[3]
}
