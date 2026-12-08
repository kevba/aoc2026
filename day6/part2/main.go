package main

import (
	"aoc2026"
	"fmt"
	"math"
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
var MAX_Y = 0

// this has a 50.50 change of the right output :(
// technically not a real solution
func solve(lines []string) string {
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

	MAX_Y = int(math.Sqrt(float64(len(lights))))
	corners := []int{}
	for light, conns := range lights {
		if len(conns) == 2 {
			corners = append(corners, light)
		}
	}
	start := corners[0]

	next := buildGrid(start)
	for {
		if len(next) == 0 {
			break
		}
		newnext := []int{}
		for _, n := range next {
			newnext = append(newnext, buildGrid(n)...)
		}
		next = aoc2026.Set(newnext)
	}

	flipX := false
	if nodeMap[1].x < nodeMap[2].x {
		flipX = true
	}

	flipY := false
	if nodeMap[1].y > nodeMap[2].y {
		flipY = true
	}

	offsetX1 := 47 - nodeMap[1].x
	if flipX {
		offsetX1 = 47 - (MAX_Y - nodeMap[1].x)
	}

	offsetY1 := 30 - nodeMap[1].y
	if flipY {
		offsetY1 = 30 - (MAX_Y - nodeMap[1].y)
	}

	reproject := func(n Node) Node {
		newNode := Node{id: n.id, x: n.x, y: n.y}
		if flipX {
			newNode.x = MAX_Y - newNode.x
		}
		if flipY {
			newNode.y = MAX_Y - newNode.y
		}
		newNode.x += offsetX1
		newNode.y += offsetY1
		return newNode
	}

	reprojected := reproject(nodeMap[2026])
	result := fmt.Sprintf("%v,%v", reprojected.x, reprojected.y)

	return result
}

var nodeMap = map[int]Node{}
var initialDirectionFlag = true

func buildGrid(light int) []int {
	connectsTo := lights[light]
	connectingNodes := []Node{}

	next := []int{}
	for _, conn := range connectsTo {
		if node, ok := nodeMap[conn]; ok {
			connectingNodes = append(connectingNodes, node)
		} else {
			next = append(next, conn)
		}
	}

	if _, ok := nodeMap[light]; ok {
		return next
	}

	if len(connectingNodes) == 0 {
		nodeMap[light] = Node{x: 0, y: 0, id: light}
		return next
	}

	if len(connectingNodes) == 1 {
		parent := connectingNodes[0]
		// connectionsToParent := lights[parent.id]
		x := parent.x
		y := parent.y

		if x == 0 && y == 0 {
			if initialDirectionFlag {
				initialDirectionFlag = false
				y = 1
			} else {
				x = 1
			}
		} else if parent.x == 0 {
			y = parent.y + 1
		} else if parent.y == 0 {
			x = parent.x + 1
		}
		nodeMap[light] = Node{x: x, y: y, id: light}
		return next
	}

	if len(connectingNodes) == 2 {
		x := max(connectingNodes[0].x, connectingNodes[1].x)
		y := max(connectingNodes[0].y, connectingNodes[1].y)

		nodeMap[light] = Node{x: x, y: y, id: light}

		return next
	}

	return next
}

type Node struct {
	id int
	x  int
	y  int
}
