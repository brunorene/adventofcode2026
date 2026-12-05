package main

import (
	"bufio"
	"strings"
)

func part2(input string) int {
	scanner := bufio.NewScanner(strings.NewReader(input))

	var fullCode string

	for scanner.Scan() {
		code := scanner.Text()

		fullCode += code
	}

	return shortestCommand(fullCode)
}
