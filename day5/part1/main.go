package main

import (
	"aoc2026"
	"fmt"
	"math"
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

var instructions = []instruction{}

func solve(lines []string) int {

	for _, instructionString := range strings.Split(lines[0], " ") {
		instructions = append(instructions, instructionFromString(instructionString))
	}

	results := calculate(0, 0)
	uniqueResults := aoc2026.Set(results)
	slices.Sort(uniqueResults)
	total := 0
	for _, n := range uniqueResults {
		total += n
	}

	return total

}

func calculate(value int, c int) []int {
	if c > 2 {
		return []int{value}
	}

	values := []int{}
	for _, instr := range instructions {
		newValue := instr.calc(value)
		values = append(values, newValue)
		values = append(values, calculate(newValue, c+1)...)
	}

	return values
}

func instructionFromString(s string) instruction {
	addRegexp := regexp.MustCompile(`\[([0-9])\]`)
	if addRegexp.MatchString(s) {
		matches := addRegexp.FindStringSubmatch(s)
		return add{value: aoc2026.Atoi(matches[1])}
	}

	multiplyRegexp := regexp.MustCompile(`\[\*([0-9])\]`)
	if multiplyRegexp.MatchString(s) {
		matches := multiplyRegexp.FindStringSubmatch(s)
		return multiply{value: aoc2026.Atoi(matches[1])}
	}

	divRegexp := regexp.MustCompile(`\[/([0-9])\]`)
	if divRegexp.MatchString(s) {
		matches := divRegexp.FindStringSubmatch(s)
		return div{value: aoc2026.Atoi(matches[1])}
	}
	replaceRegexp := regexp.MustCompile(`\[([0-9])->([0-9])\]`)
	if replaceRegexp.MatchString(s) {
		matches := replaceRegexp.FindStringSubmatch(s)
		return replace{find: aoc2026.Atoi(matches[1]), replace: aoc2026.Atoi(matches[2])}
	}
	octRegexp := regexp.MustCompile(`\[oct\]`)
	if octRegexp.MatchString(s) {
		return oct{}
	}
	backspaceRegexp := regexp.MustCompile(`\[bksp\]`)
	if backspaceRegexp.MatchString(s) {
		return backspace{}
	}
	panic(fmt.Sprintf("invalid instruction: %s", s))
}

type instruction interface {
	calc(v int) int
}

type add struct {
	value int
}

func (n add) calc(v int) int {
	return v*10 + n.value
}

type multiply struct {
	value int
}

func (m multiply) calc(v int) int {
	return v * m.value
}

type div struct {
	value int
}

func (d div) calc(v int) int {
	if v == 0 {
		return 0
	}
	return int(math.Floor(float64(v) / float64(d.value)))
}

type replace struct {
	find    int
	replace int
}

func (r replace) calc(v int) int {
	replaced := strings.ReplaceAll(fmt.Sprint(v), fmt.Sprint(r.find), fmt.Sprint(r.replace))
	return aoc2026.Atoi(replaced)
}

type oct struct {
}

func (o oct) calc(v int) int {
	return aoc2026.Atoi(fmt.Sprintf("%o", v))
}

type backspace struct {
}

func (b backspace) calc(v int) int {
	str := fmt.Sprint(v)
	if len(str) == 0 {
		return 0
	}
	str = str[:len(str)-1]
	if len(str) == 0 {
		return 0
	}

	return aoc2026.Atoi(str)
}
