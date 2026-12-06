package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		name  string
		input []button
		want  int
	}{
		// [9] [*9] [/2] [1->9] [oct] [bksp]
		{name: "test 1", input: []button{
			appd{9},
			mul{9},
			div{2},
			repl{"1", "9"},
			oct{},
			bksp{},
		}, want: 4268},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, part1(tt.input))
		})
	}
}
