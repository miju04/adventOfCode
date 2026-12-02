package main

import (
	"log"
	"os"
)

var byteMap = map[byte]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func calculateDistance(from, to int) int {
	stepsToTake := to - from
	if stepsToTake <= 0 {
		stepsToTake = 6 + stepsToTake
	}
	return stepsToTake
}

func main() {
	input, _ := os.ReadFile("input")
	input = input[:len(input)-1] // remove trailing newline

	appearanceCounter := map[int]int{0: 0, 1: 0, 2: 0, 3: 0, 4: 0, 5: 0}
	current := 0
	traveledPartOne := 0
	for _, b := range input {
		instruction := byteMap[b]
		appearanceCounter[instruction]++

		traveledPartOne += calculateDistance(current, instruction)
		current = instruction
	}

	current = 0
	traveledPartTwo := 0
	for {
		furthest := -1
		distance := 0
		for key, count := range appearanceCounter {
			if count == 0 {
				continue
			}
			currentDistance := calculateDistance(current, key)
			if currentDistance > distance {
				furthest = key
				distance = currentDistance
			}
		}
		if furthest < 0 {
			break
		}

		traveledPartTwo = traveledPartTwo + distance + 6*(appearanceCounter[furthest]-1)
		current = furthest
		appearanceCounter[furthest] = 0
	}

	log.Printf("Total steps traveled part one: %d", traveledPartOne)
	log.Printf("Total steps traveled part two: %d", traveledPartTwo)
}
