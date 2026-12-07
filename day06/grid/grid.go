package grid

import (
	"bufio"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var separators = regexp.MustCompile(`[,-]`)

type Tangled map[int]map[int]struct{}

func Parse(input string) Tangled {
	scanner := bufio.NewScanner(strings.NewReader(input))

	grid := make(Tangled)

	for scanner.Scan() {
		line := scanner.Text()

		parts := separators.Split(line, -1)

		val, _ := strconv.Atoi(parts[0])

		if _, exist := grid[val]; !exist {
			grid[val] = make(map[int]struct{})
		}

		for idx := 1; idx < len(parts); idx++ {
			next, _ := strconv.Atoi(parts[idx])

			if _, exist := grid[next]; !exist {
				grid[next] = make(map[int]struct{})
			}

			grid[next][val] = struct{}{}
			grid[val][next] = struct{}{}
		}
	}

	return grid
}

func (t Tangled) Corners() (result []int) {
	for id, nbs := range t {
		if len(nbs) == 2 {
			result = append(result, id)
		}
	}

	return result
}

func (t Tangled) Grids(corner int) (result [2][][]int) {
	for i, next := range t.neighbours(corner) {
		result[i] = t.grid(append([]int{corner}, t.side(next, corner)...))
	}

	return result
}

func (t Tangled) grid(topLine []int) (result [][]int) {
	result = append(result, topLine)

	for row := 1; row < len(topLine); row++ {
		result = append(result, make([]int, len(topLine)))

		others := []int{result[row-1][1]}
		if row > 1 {
			others = append(others, result[row-2][0])
		}

		result[row][0] = t.remainder(result[row-1][0], others...)

		for col := 1; col < len(topLine); col++ {
			neighTop := t.neighbours(result[row-1][col])
			neighLeft := t.neighbours(result[row][col-1])

			result[row][col] = t.common(neighTop, neighLeft, result[row-1][col-1])
		}
	}

	return result
}

func (t Tangled) common(s1, s2 []int, others ...int) int {
	for _, v1 := range s1 {
		for _, v2 := range s2 {
			if v1 == v2 && !slices.Contains(others, v1) {
				return v1
			}
		}
	}

	panic(fmt.Sprintf("remainder: unexpected reach %v %v %v", s1, s2, others))
}

func (t Tangled) remainder(current int, others ...int) int {
	for _, nb := range t.neighbours(current) {
		if !slices.Contains(others, nb) {
			return nb
		}
	}

	panic(fmt.Sprintf("remainder: unexpected reach %d %v", current, others))
}

func (t Tangled) neighbours(id int) (result []int) {
	if t[id] == nil {
		return nil
	}

	return slices.Collect(maps.Keys(t[id]))
}

func (t Tangled) isMargin(id int) bool {
	return len(t[id]) == 3
}

func (t Tangled) isCorner(id int) bool {
	return len(t[id]) == 2
}

func (t Tangled) side(current int, before int) (result []int) {
	if t.isCorner(current) {
		return []int{current}
	}

	if !t.isMargin(current) {
		return nil
	}

	for _, next := range t.neighbours(current) {
		if next == before {
			continue
		}

		line := t.side(next, current)

		if line == nil {
			continue
		}

		return append([]int{current}, line...)
	}

	return nil
}
