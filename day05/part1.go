package main

import (
	"fmt"
	"strings"
)

func part1(buttons []button) int {
	numbers := make(map[int]string)

	for _, b1 := range buttons {
		if val := b1.press(0); val > 0 {
			numbers[val], _ = strings.CutPrefix(fmt.Sprintf("%s,%s", numbers[val], b1.output()), ",")
		}

		for _, b2 := range buttons {
			if val := b2.press(b1.press(0)); val > 0 {
				numbers[val], _ = strings.CutPrefix(
					fmt.Sprintf("%s,%s%s", numbers[val], b1.output(), b2.output()), ",")
			}

			for _, b3 := range buttons {
				if val := b3.press(b2.press(b1.press(0))); val > 0 {
					numbers[val], _ = strings.CutPrefix(
						fmt.Sprintf("%s,%s%s%s", numbers[val], b1.output(), b2.output(), b3.output()), ",")
				}
			}
		}
	}

	var sum int

	for k := range numbers {
		sum += k
	}

	return sum
}
