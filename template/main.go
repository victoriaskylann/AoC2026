package main

import (
	"fmt"

	"aoc2026/internal/input"
)

func main() {
	data := input.Read(input.Path())
	fmt.Println("Part 1:", part1(data))
	fmt.Println("Part 2:", part2(data))
}

func part1(data string) int {
	lines := input.Lines(data)
	_ = lines
	return 0
}

func part2(data string) int {
	lines := input.Lines(data)
	_ = lines
	return 0
}
