package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{name: "1. 1 square", input: `#...#
		.....
		.....
		.....
		#...#`,
			want: 1},
		{name: "2. 1 square", input: `.#..#
		.....
		.....
		.#..#
		.....`,
			want: 1},
		{name: "3. 1 square", input: `.....
		.....
		.##..
		.##..
		.....`,
			want: 1},
		{name: "4. 1 square", input: `#.###
		.##.#
		##.##
		.#.#.
		.##.#`,
			want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, findSquares(tt.input, partOf, exactlyOneZero))
		})
	}
}
