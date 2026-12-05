package main

import (
	"bufio"
	"strings"
)

func part1(input string) int {
	scanner := bufio.NewScanner(strings.NewReader(input))

	var sum int

	for scanner.Scan() {
		code := scanner.Text()

		sum += shortestCommand(code)
	}

	return sum
}

func shortestCommand(code string) int {
	for ln := 1; ln <= len(code); ln++ {
		vals := []rune{}

		var invalid bool

		for idx, c := range code {
			if len(vals) < ln {
				vals = append(vals, c)
			}

			if vals[idx%ln] == '?' && code[idx] != '?' {
				vals[idx%ln] = rune(code[idx])
			}

			if vals[idx%ln] != rune(code[idx]) && code[idx] != '?' {
				invalid = true
			}
		}

		if invalid {
			continue
		}

		return len(vals)
	}

	panic("nothing was found!")
}
