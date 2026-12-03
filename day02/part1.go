package main

import (
	"strings"
)

func steps(start, end rune) int {
	pos := "roygbvroygbv"

	st := string(start)
	en := string(end)

	idx1 := strings.Index(pos, st)
	idx2 := strings.Index(pos[idx1+1:], en) + idx1 + 1

	return idx2 - idx1
}

func part1(input string) int {
	var sum int

	start := 'r'

	for _, c := range input {
		sum += steps(start, c)

		start = c
	}

	return sum
}
