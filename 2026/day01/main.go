package main

import (
	"bufio"
	"log"
	"os"
	"strconv"
)

type entry struct {
	id, count int
}

func main() {
	file, _ := os.Open("input")

	scanner := bufio.NewScanner(file)

	counters := make(map[int]int)

	for scanner.Scan() {
		line := scanner.Text()
		number, _ := strconv.Atoi(line)
		if _, ok := counters[number]; !ok {
			counters[number] = 0
		}
		counters[number]++
	}

	var top3, lowest3 [3]entry

	for number, count := range counters {
		for i := range top3 {
			if top3[i].id == 0 || count > top3[i].count {
				// Shift elements to the right
				for j := 2; j > i; j-- {
					top3[j] = top3[j-1]
				}
				top3[i] = entry{id: number, count: count}
				break
			}
		}
		for i := range lowest3 {
			if lowest3[i].id == 0 || count < lowest3[i].count {
				// Shift elements to the right
				for j := 2; j > i; j-- {
					lowest3[j] = lowest3[j-1]
				}
				lowest3[i] = entry{id: number, count: count}
				break
			}
		}
	}
	answerPartOne := 1
	for i := range top3 {
		answerPartOne *= top3[i].id
	}
	answerPartTwo := 1
	for i := range lowest3 {
		answerPartTwo *= lowest3[i].id
	}

	log.Printf("Answer Part One: %d", answerPartOne)
	log.Printf("Answer Part Two: %d", answerPartTwo)
}
