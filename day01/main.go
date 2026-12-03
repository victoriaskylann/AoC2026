package main

import (
	"aoc2026/internal/input"
	"fmt"
	"strconv"
)

func main() {
	data := input.Read(input.Path())
	// fmt.Println("Part 1:", part1(data))
	fmt.Println("Part 2:", part2(data))
}

func part1(data string) int {
	lines := input.Lines(data)
	agc := make(map[string]int)
	for i := range len(lines) {
		value, ok := agc[lines[i]]
		if ok { 
			agc[lines[i]] = value + 1
		} else {
			agc[lines[i]] = 0
			
		}
	}

	topKeys := [3]string{"n/a", "n/a", "n/a"}
	topVals := [3]int{0, 0, 0}
	for key, value := range agc {
		if  value > topVals[0] {
			topKeys[0] = key
			topVals[0] = value
		} 
    }
	agc[topKeys[0]] = 0

	for key, value := range agc {
		if  value > topVals[1] {
			topKeys[1] = key
			topVals[1] = value
		} 
    }

	agc[topKeys[1]] = 0

	for key, value := range agc {
		if  value > topVals[2] {
			topKeys[2] = key
			topVals[2] = value
		} 
    }
	fmt.Println(topKeys)
	
	aKey, err := strconv.Atoi(topKeys[0])
	if err != nil {
        // ... handle error
        panic(err)
    }
	bKey, err := strconv.Atoi(topKeys[1])
	if err != nil {
        // ... handle error
        panic(err)
    }

	cKey, err := strconv.Atoi(topKeys[2])
	if err != nil {
        // ... handle error
        panic(err)
    }
	return aKey * bKey * cKey
}

func part2(data string) int {
	lines := input.Lines(data)
	agc := make(map[string]int)
	for i := range len(lines) {
		value, ok := agc[lines[i]]
		if ok { 
			agc[lines[i]] = value + 1
		} else {
			agc[lines[i]] = 0
			
		}
	}

	topKeys := [3]string{"n/a", "n/a", "n/a"}
	topVals := [3]int{10000000000, 10000000000, 10000000000}
	for key, value := range agc {
		if  value < topVals[0] {
			topKeys[0] = key
			topVals[0] = value
		} 
    }
	agc[topKeys[0]] = 10000000000

	for key, value := range agc {
		if  value < topVals[1] {
			topKeys[1] = key
			topVals[1] = value
		} 
    }

	agc[topKeys[1]] = 10000000000

	for key, value := range agc {
		if  value < topVals[2] {
			topKeys[2] = key
			topVals[2] = value
		} 
    }
	fmt.Println(topKeys)
	
	aKey, err := strconv.Atoi(topKeys[0])
	if err != nil {
        // ... handle error
        panic(err)
    }
	bKey, err := strconv.Atoi(topKeys[1])
	if err != nil {
        // ... handle error
        panic(err)
    }

	cKey, err := strconv.Atoi(topKeys[2])
	if err != nil {
        // ... handle error
        panic(err)
    }
	return aKey * bKey * cKey
}
