package main

import (
	"adventofcode2026/day06/grid"
	"fmt"
	"slices"
)

func part2(input string) string {
	targets := map[int][2]int{
		1: {47, 30},
		2: {29, 59},
		3: {56, 35},
	}

	tang := grid.Parse(input)

	for _, corner := range tang.Corners() {
		grids := tang.Grids(corner)

		ids := make(map[int][2]int)

		for _, grid := range grids {
			for x, row := range grid {
				for y, val := range row {
					if slices.Contains([]int{1, 2, 3}, val) {
						ids[val] = [2]int{x, y}
					}
				}
			}

			xDiffs := [3]int{targets[1][0] - ids[1][0], targets[2][0] - ids[2][0], targets[3][0] - ids[3][0]}
			yDiffs := [3]int{targets[1][1] - ids[1][1], targets[2][1] - ids[2][1], targets[3][1] - ids[3][1]}

			if xDiffs[0] == xDiffs[1] && xDiffs[1] == xDiffs[2] && yDiffs[0] == yDiffs[1] && yDiffs[1] == yDiffs[2] {
				for x, row := range grid {
					for y, val := range row {
						if val == 2026 {
							return fmt.Sprintf("%d,%d", x+xDiffs[0], y+yDiffs[0])
						}
					}
				}
			}
		}
	}

	panic("something went wrong")
}
