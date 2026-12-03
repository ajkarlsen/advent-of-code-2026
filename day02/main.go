package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
)

func main() {
	data, err := os.ReadFile("day02/input.txt")
	if err != nil {
		fmt.Println(err)
		return
	}

	data = bytes.TrimSpace(data)
	inst := string(data)

	fmt.Println("Part 1:", solve(inst))
	fmt.Println("Part 2:", solve(reorder(inst)))
}

func solve(inst string) int {

	charCodes := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	currentPos := 0
	distance := 0

	for _, char := range inst {
		targetPos := charCodes[char]

		if targetPos > currentPos {
			distance += targetPos - currentPos
		} else {
			distance += 6 - (currentPos - targetPos)
		}
		currentPos = targetPos

	}
	return distance
}

func reorder(inst string) string {
	seq := []string{"r", "v", "b", "g", "y", "o"}
	newInst := ""
	for _, char := range seq {
		count := strings.Count(inst, char)
		newInst += strings.Repeat(char, count)
	}
	return newInst
}
