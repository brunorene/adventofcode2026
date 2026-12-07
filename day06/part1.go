package main

import (
	"adventofcode2026/day06/grid"
)

func part1(input string) int {
	tang := grid.Parse(input)

	corners := tang.Corners()

	grids := tang.Grids(corners[0])

	return grids[0][len(grids[0])/2][len(grids[0])/2]
}
