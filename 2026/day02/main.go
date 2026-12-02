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

func main() {
	input, _ := os.ReadFile("input")
	input = input[:len(input)-1] // remove trailing newline

	current := 0
	traveled := 0
	for _, b := range input {
		instruction := byteMap[b]

		stepsToTake := instruction - current
		if stepsToTake <= 0 {
			stepsToTake = 6 + stepsToTake
		}
		current = instruction
		traveled += stepsToTake
	}

	log.Printf("Total steps traveled: %d", traveled)
}
