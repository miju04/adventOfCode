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

func selectThree(counters map[int]int, ranksBefore func(entry, entry) bool) []entry {
	selected := make([]entry, 0, 3)
	for id, count := range counters {
		candidate := entry{id: id, count: count}

		i := 0
		for i < len(selected) && !ranksBefore(candidate, selected[i]) {
			i++
		}
		if len(selected) == 3 && i == 3 {
			continue
		}

		if len(selected) < 3 {
			selected = append(selected, candidate)
		}
		copy(selected[i+1:], selected[i:])
		selected[i] = candidate
	}

	return selected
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

	top3 := selectThree(counters, func(a, b entry) bool { return a.count > b.count })
	lowest3 := selectThree(counters, func(a, b entry) bool { return a.count < b.count })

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
