package main

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Pair struct {
	key   string
	value int
}

func main() {
	data, err := os.ReadFile("day01/input.txt")

	if err != nil {
		fmt.Println(err)
	}

	data = bytes.TrimSpace(data)
	input := strings.Split(string(data), "\n")

	m := make(map[string]int)

	for _, line := range input {
		m[line]++
	}

	pairs := make([]Pair, 0)
	for k, v := range m {
		pairs = append(pairs, Pair{key: k, value: v})
	}

	largestComp := func(a, b int) int {
		if a < b {
			return 1
		}
		if a > b {
			return -1
		}
		return 0
	}

	slices.SortFunc(pairs, func(a, b Pair) int {
		return largestComp(a.value, b.value)
	})

	topThree := make([]int, 0)
	for i := range 3 {
		val, err := strconv.Atoi(pairs[i].key)
		if err != nil {
			fmt.Println(err)
		}
		topThree = append(topThree, val)
	}

	botThree := make([]int, 0)
	for i := range 3 {
		val, err := strconv.Atoi(pairs[len(pairs)-1-i].key)
		if err != nil {
			fmt.Println(err)
		}
		botThree = append(botThree, val)
	}

	answer1 := topThree[0] * topThree[1] * topThree[2]
	answer2 := botThree[0] * botThree[1] * botThree[2]
	fmt.Println("top three:", answer1, "bot three:", answer2)
}
