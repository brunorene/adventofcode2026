package main

import (
	"bufio"
	_ "embed"
	"sort"
	"strings"
)

//go:embed input
var input string

func main() {
	println("part 1:", findSquares(input, partOf, exactlyOneZero))
	println("part 2:", findSquares(input, partOf, notTheSame))
}

func exactlyOneZero(i1, i2 int) bool { return notTheSame(i1, i2) && (i1 == 0 || i2 == 0) }

func notTheSame(i1, i2 int) bool { return i1 != 0 || i2 != 0 }

type coords struct {
	x, y int
}

type square []coords

func (s square) Less(i, j int) bool {
	if s[i].x < s[j].x {
		return true
	}

	if s[i].x > s[j].x {
		return false
	}

	return s[i].y < s[j].y
}

func (s square) Len() int {
	return len(s)
}

func (s square) Swap(i, j int) {
	aux := s[j]
	s[j] = s[i]
	s[i] = aux
}

func (s square) Key() [4]coords {
	return [4]coords{s[0], s[1], s[2], s[3]}
}

func findSquares(input string, partOf func(coords, map[coords]struct{}, func(int, int) bool) []square, accept func(int, int) bool) int {
	scanner := bufio.NewScanner(strings.NewReader(input))

	var y int

	forest := make(map[coords]struct{})

	for scanner.Scan() {
		line := scanner.Text()
		line = strings.ReplaceAll(line, "\t", "")

		for x, c := range line {
			if c == '#' {
				forest[coords{x, y}] = struct{}{}
			}
		}

		y++
	}

	squares := make(map[[4]coords]struct{})

	for tree := range forest {
		found := partOf(tree, forest, accept)

		for _, f := range found {
			squares[f.Key()] = struct{}{}
		}
	}

	return len(squares)
}

func partOf(tree coords, forest map[coords]struct{}, accept func(int, int) bool) (found []square) {
	for c := range forest {
		diffX := c.x - tree.x
		diffY := c.y - tree.y

		if !accept(diffX, diffY) {
			continue
		}

		_, exist1 := forest[coords{c.x - diffY, c.y + diffX}]
		_, exist2 := forest[coords{c.x - diffY - diffX, c.y + diffX - diffY}]
		if exist1 && exist2 {
			newSquare := square{c, tree, coords{c.x - diffY, c.y + diffX}, coords{c.x - diffY - diffX, c.y + diffX - diffY}}

			sort.Sort(newSquare)

			found = append(found, newSquare)
		}
	}

	return found
}
