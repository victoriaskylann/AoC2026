package main

import "testing"

// Paste the puzzle's example input here.
const example = ``

func TestPart1(t *testing.T) {
	want := 0 // expected answer for the example
	if got := part1(example); got != want {
		t.Errorf("part1() = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	want := 0 // expected answer for the example
	if got := part2(example); got != want {
		t.Errorf("part2() = %d, want %d", got, want)
	}
}
