package main

import (
	"aoc2026"
	"fmt"
	"maps"
	"regexp"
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

var locations map[string]Instruct = map[string]Instruct{}

func buildLocation(id string) {
	if locations[id].instructions == nil {
		locations[id] = Instruct{
			val:          coord{-1, -1},
			instructions: map[string]coord{},
		}
	}
}

func solve(lines []string) string {

	for _, line := range lines {
		instructionParts := strings.SplitN(line, " ", 2)
		id := instructionParts[0]

		buildLocation(id)
		locations[id].instructions[instructionParts[1]] = coord{-1, -1}

		if ok, a, b := getBetween(instructionParts[1]); ok {
			aLin := fmt.Sprintf("linear %v %v", id, b)
			buildLocation(a)
			locations[a].instructions[aLin] = coord{-1, -1}

			bLin := fmt.Sprintf("linear %v %v", id, a)
			buildLocation(b)
			locations[b].instructions[bLin] = coord{-1, -1}
		}

		if ok, dx, dy, a := getFrom(instructionParts[1]); ok {
			aLin := fmt.Sprintf("is %+d,%+d from %v", dx*-1, dy*-1, id)
			buildLocation(a)
			locations[a].instructions[aLin] = coord{-1, -1}
		}
	}

	var stack = []string{}

	x, y, _ := getCoords("X", stack)
	result := fmt.Sprintf("%v,%v", x, y)

	return result
}

func getCoords(id string, topStack []string) (int, int, bool) {
	stack := slices.Clone(topStack)
	currentInstructions := locations[id].instructions
	if slices.Contains(stack, id) {
		return -1, -1, true
	}
	stack = append(stack, id)
	defer func() {
		stack = stack[:len(stack)-1]
	}()

	for current, currentCoord := range maps.Clone(currentInstructions) {
		if currentCoord.x != -1 && currentCoord.y != -1 {
			return currentCoord.x, currentCoord.y, false
		}

		ok, x, y := getAt(current)
		if ok {
			if x != -1 && y != -1 {
				locations[id].instructions[current] = coord{x, y}
				return x, y, false
			} else {
				delete(locations[id].instructions, current)
			}
		}

		ok, dx, dy, fromID := getFrom(current)
		if ok {
			nx, ny, rec := getCoords(fromID, stack)
			if nx != -1 && ny != -1 {
				locations[id].instructions[current] = coord{nx + dx, ny + dy}
				return nx + dx, ny + dy, false
			}
			if !rec {
				delete(locations[id].instructions, current)
			}
		}

		ok, id1, id2 := getBetween(current)
		if ok {
			x1, y1, rec1 := getCoords(id1, stack)
			x2, y2, rec2 := getCoords(id2, stack)
			if x1 != -1 && y1 != -1 && x2 != -1 && y2 != -1 {
				x := (x1 + x2) / 2
				y := (y1 + y2) / 2
				locations[id].instructions[current] = coord{x, y}
				return x, y, false
			}
			if !rec1 && !rec2 {
				delete(locations[id].instructions, current)
			}
		}

		ok, id1, id2 = getLinear(current)
		if ok {
			x1, y1, rec1 := getCoords(id1, stack)
			x2, y2, rec2 := getCoords(id2, stack)

			if x1 != -1 && y1 != -1 && x2 != -1 && y2 != -1 {
				y = 2*y1 - y2
				x = 2*x1 - x2
				locations[id].instructions[current] = coord{x, y}
				return x, y, false
			}
			if !rec1 && !rec2 {
				delete(locations[id].instructions, current)
			}
		}
	}

	return -1, -1, len(locations[id].instructions) > 0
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

func getLinear(instruction string) (bool, string, string) {
	r := regexp.MustCompile(`linear ([A-Z]*) ([A-Z]*)`)
	matches := r.FindStringSubmatch(instruction)
	if len(matches) != 3 {
		return false, "", ""
	}
	return true, matches[1], matches[2]
}

type Instruct struct {
	val          coord
	instructions map[string]coord
}

type coord struct {
	x int
	y int
}
