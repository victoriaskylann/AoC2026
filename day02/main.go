package main

import (
	"fmt"
	"slices"
	"strings"

	"aoc2026/internal/input"
)

func main() {
	data := input.Read(input.Path())
	// fmt.Println("Part 1:", part1(data))
	fmt.Println("Part 2:", part2(data))
}

func part1(data string) int {
	waypoints := [6]string{"r","o","y","g","b","v"}
	lines := input.Lines(data)
	program := strings.Split(lines[0], "")
	position := 0
	distanceTraveled := 0

	for i := range len(program) {
		nextStep := slices.Index(waypoints[:], program[i])
		// fmt.Println(nextStep)
		if (position < nextStep) {
			distanceTraveled += nextStep - position

		} else {
			distanceToEnd := 6 - position
			distanceTraveled += distanceToEnd + nextStep 
		}

		// fmt.Println(distanceTraveled)

		// fmt.Println("--")
		position = nextStep
	}
	return distanceTraveled
}

func part2(data string) int {
	lines := input.Lines(data)
	program := strings.Split(lines[0], "")
	circles := len(program) - 5

	fmt.Println(circles)
	return (circles * 6) + (5 * 5)
}
