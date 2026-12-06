package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	raw, err := os.ReadFile("day04/input.txt")
	if err != nil {
		fmt.Println(err)
	}
	longCode := strings.ReplaceAll(string(raw), "\n", "")
	barcodes := strings.Split(strings.TrimSpace(string(raw)), "\n")

	solvePart1(barcodes)
	solvePart2(longCode)
}

func solvePart1(barcodes []string) {
	count := 0
	for _, barcode := range barcodes {
		count += minInstructions(barcode)
	}
	fmt.Println("part1", count)
}

func minInstructions(barcode string) int {
	for k := 1; k < len(barcode); k++ {
		if isValid(barcode, k) {
			return k
		}
	}
	return len(barcode)
}

func isValid(barcode string, k int) bool {
	pattern := make([]byte, k)

	for i := 0; i < len(barcode); i++ {
		clr := barcode[i]
		if clr == '?' {
			continue
		}

		slot := i % k
		if pattern[slot] == 0 {
			pattern[slot] = clr
		} else if pattern[slot] != clr {
			return false
		}
	}
	return true
}

func solvePart2(barcode string) {
	fmt.Println("part2", minInstructions(barcode))
}
