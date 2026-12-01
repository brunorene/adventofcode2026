package main

import (
	"bufio"
	_ "embed"
	"maps"
	"slices"
	"strconv"
	"strings"
)

//go:embed input
var input string

func main() {
	println("part 1:", solution(input, slices.Max, func(i int) int { return i - 1 }))
	println("part 2:", solution(input, slices.Min, func(i int) int { return i + 1 }))
}

func solution(input string, choose func([]int) int, increment func(int) int) int {
	scanner := bufio.NewScanner(strings.NewReader(input))

	counter := make(map[int]int)

	for scanner.Scan() {
		line := scanner.Text()

		num, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}

		counter[num] = counter[num] + 1
	}

	edgeCount := choose(slices.Collect(maps.Values(counter)))

	common := []int{}

	for {
		for n, c := range counter {
			if len(common) == 3 {
				return common[0] * common[1] * common[2]
			}

			if c == edgeCount {
				common = append(common, n)

				continue
			}
		}

		edgeCount = increment(edgeCount)
	}
}
