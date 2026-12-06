package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart2(t *testing.T) {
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
		}, want: 35332647},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, part2(tt.input))
		})
	}
}
