package main

import (
	"slices"
	"strings"
)

func commands(input string) map[rune]int {
	result := make(map[rune]int)

	for _, c := range input {
		if c == '\n' {
			continue
		}

		result[c] += 1
	}

	return result
}

func commOrder(start rune) string {
	comms := []byte("roygbv")
	slices.Reverse(comms)

	return string(start) + string(strings.ReplaceAll(string(comms), string(start), ""))
}

func part2(input string) int {
	var sum int

	start := 'r'

	comms := commands(input)

	var rearranged strings.Builder

	for len(comms) > 0 {
		commands := commOrder(start)

		var used rune

		for _, used = range commands {
			if comms[used] > 0 {
				rearranged.WriteRune(used)

				sum += steps(start, used)

				comms[used] -= 1
				if comms[used] == 0 {
					delete(comms, used)
				}

				break
			}
		}

		start = used
	}

	return sum
}
