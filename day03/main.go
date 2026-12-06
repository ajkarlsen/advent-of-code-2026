package main

import (
	"fmt"
	"os"
	"strings"
)

type Point struct {
	Row, Col int
}

func main() {
	data, err := os.ReadFile("day03/input.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(solvePart1(string(data)))
	fmt.Println(solvePart2(string(data)))

}

func solvePart1(raw string) int {
	input := strings.Split(strings.TrimSpace(raw), "\n")
	rows := len(input)
	cols := len(input[0])
	squareCount := 0

	for row := range rows {
		for col := range cols {
			if input[row][col] != '#' {
				continue
			}
			for d := 1; row+d < rows && col+d < cols; d++ {
				if input[row+d][col] == '#' && input[row][col+d] == '#' && input[row+d][col+d] == '#' {
					squareCount++
				}
			}
		}
	}
	return squareCount
}

func isTree(grid []string, r, c int) bool {
	if r < 0 || r >= len(grid) || c < 0 || c >= len(grid[0]) {
		return false
	}
	return grid[r][c] == '#'
}

func solvePart2(raw string) int {
	input := strings.Split(strings.TrimSpace(raw), "\n")
	rows := len(input)
	cols := len(input[0])
	squareCount := 0

	points := []Point{}

	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			if isTree(input, row, col) {
				points = append(points, Point{Row: row, Col: col})
			}

		}
	}
	for _, a := range points {
		for _, b := range points {
			dr := b.Row - a.Row
			dc := b.Col - a.Col

			if dr < 0 || dc <= 0 {
				continue
			}

			if isTree(input, b.Row+dc, b.Col-dr) && isTree(input, a.Row+dc, a.Col-dr) {
				squareCount++
			}
		}
	}

	return squareCount
}
