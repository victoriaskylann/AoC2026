// Package input holds shared helpers for loading and parsing puzzle input.
package input

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// Path returns the input file to use for a day. If a path was given as the
// first command-line argument it is used; otherwise it defaults to
// "input.txt" in the same directory as the calling day's source file, so
// `go run ./day01` works from anywhere in the repo.
func Path() string {
	if len(os.Args) > 1 {
		return os.Args[1]
	}
	_, file, _, ok := runtime.Caller(1)
	if !ok {
		return "input.txt"
	}
	return filepath.Join(filepath.Dir(file), "input.txt")
}

// Read returns the file contents with trailing newlines trimmed.
func Read(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "reading input: %v\n", err)
		os.Exit(1)
	}
	return strings.TrimRight(string(data), "\r\n")
}

// Lines splits text into lines.
func Lines(s string) []string {
	return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
}

// Blocks splits text into groups separated by blank lines.
func Blocks(s string) []string {
	return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n\n")
}

// Ints parses every whitespace- or comma-separated integer in s.
func Ints(s string) []int {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r == ' ' || r == ',' || r == '\n' || r == '\t' || r == '\r'
	})
	nums := make([]int, 0, len(fields))
	for _, f := range fields {
		nums = append(nums, Atoi(f))
	}
	return nums
}

// Atoi converts a string to an int, panicking on bad input (fine for puzzles).
func Atoi(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(err)
	}
	return n
}

// Grid splits text into a 2D slice of runes.
func Grid(s string) [][]rune {
	lines := Lines(s)
	grid := make([][]rune, len(lines))
	for i, l := range lines {
		grid[i] = []rune(l)
	}
	return grid
}
