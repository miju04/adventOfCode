package main

import (
	"bufio"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

type Machine struct {
	diagram             int
	buttons             []int
	joltageRequirements []int
}

func minimumButtonsPressedDiagram(machine Machine) int {
	min := math.MaxInt
	for combinationMask := 0; combinationMask < (1 << len(machine.buttons)); combinationMask++ {
		count, diagram := 0, 0
		for i, button := range machine.buttons {
			if (combinationMask & (1 << i)) != 0 {
				count++
				diagram = diagram ^ button
			}
		}
		if diagram == machine.diagram {
			if count < min {
				min = count
			}
		}
	}
	return min
}

func partOne(machines []Machine) int {
	result := 0
	for _, machine := range machines {
		result += minimumButtonsPressedDiagram(machine)
	}
	return result
}

func main() {
	file, _ := os.Open("test.txt")

	scanner := bufio.NewScanner(file)

	var machines []Machine
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, " ")
		diagramStr := strings.Split(parts[0][1:len(parts[0])-1], "")
		diagram := 0
		for i := range diagramStr {
			if diagramStr[i] == "#" {
				diagram |= (1 << i)
			}
		}

		var buttons []int
		for i := 1; i < len(parts)-1; i++ {
			buttonStr := strings.Split(parts[i][1:len(parts[i])-1], ",")
			var button int
			for j := range buttonStr {
				value, _ := strconv.Atoi(buttonStr[j])
				button |= (1 << value)
			}
			buttons = append(buttons, button)
		}

		joltageValuesStr := strings.Split(parts[len(parts)-1][1:len(parts[len(parts)-1])-1], ",")
		var joltageValues []int
		for i := range joltageValuesStr {
			value, _ := strconv.Atoi(joltageValuesStr[i])
			joltageValues = append(joltageValues, value)
		}

		machines = append(machines, Machine{diagram, buttons, joltageValues})
	}

	resultPartOne := partOne(machines)
	log.Printf("Part One: %d", resultPartOne)
}
