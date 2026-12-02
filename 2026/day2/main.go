package main

import (
	"bufio"
	"os"
	"strings"
)

func main() {
	// solveDay2Part1()
	solveDay2Part2()
}

func solveDay2Part1() {
	input := readDay2Input()
	totalDistance := calculateTotalDistance('r', input)
	println("Total distance:", totalDistance)
}

func solveDay2Part2() {
	input := readDay2Input()
	updatedInput := updateProgram(input)
	totalDistance := calculateTotalDistance('r', updatedInput)
	println("Total distance:", totalDistance)
}

func calculateWaypointDistance(start rune, end rune, m map[rune]int) int {
	startPos := m[start]
	endPos := m[end]
	if endPos <= startPos {
		endPos += 6
	}
	return endPos - startPos
}

func calculateTotalDistance(start rune, program string) int {
	m := map[rune]int{'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5, 'v': 6}
	startPos := start
	totalDistance := 0
	for _, char := range program {
		dist := calculateWaypointDistance(startPos, char, m)
		totalDistance += dist
		startPos = char
	}
	return totalDistance
}

// Update such that program is in the order of "rvbgyo" and repeat any characters as many times as they appear
func updateProgram(program string) string {
	optimalSeq := "rvbgyo"
	counts := make(map[rune]int)
	for _, char := range program {
		counts[char]++
	}
	var newProgram strings.Builder
	for _, char := range optimalSeq {
		if val, ok := counts[char]; ok {
			newProgram.WriteString(strings.Repeat(string(char), val))
		}
	}
	return newProgram.String()
}

func readDay2Input() string {
	file, err := os.Open("day2/input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var lines string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = scanner.Text()
	}
	if scanner.Err() != nil {
		panic(scanner.Err())
	}
	return lines
}
