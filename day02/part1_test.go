package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSteps(t *testing.T) {
	// roygbv
	assert.Equal(t, 1, steps('r', 'o'))
	assert.Equal(t, 1, steps('o', 'y'))
	assert.Equal(t, 1, steps('y', 'g'))
	assert.Equal(t, 1, steps('g', 'b'))
	assert.Equal(t, 1, steps('b', 'v'))
	assert.Equal(t, 1, steps('v', 'r'))

	assert.Equal(t, 2, steps('r', 'y'))
	assert.Equal(t, 2, steps('o', 'g'))
	assert.Equal(t, 2, steps('y', 'b'))
	assert.Equal(t, 2, steps('g', 'v'))
	assert.Equal(t, 2, steps('b', 'r'))
	assert.Equal(t, 2, steps('v', 'o'))

	assert.Equal(t, 3, steps('r', 'g'))
	assert.Equal(t, 3, steps('o', 'b'))
	assert.Equal(t, 3, steps('y', 'v'))
	assert.Equal(t, 3, steps('g', 'r'))
	assert.Equal(t, 3, steps('b', 'o'))
	assert.Equal(t, 3, steps('v', 'y'))

	assert.Equal(t, 6, steps('r', 'r'))
	assert.Equal(t, 6, steps('o', 'o'))
	assert.Equal(t, 6, steps('y', 'y'))
	assert.Equal(t, 6, steps('g', 'g'))
	assert.Equal(t, 6, steps('b', 'b'))
	assert.Equal(t, 6, steps('v', 'v'))
}

func TestPart1(t *testing.T) {
	assert.Equal(t, 11, part1("roygbv"))
	assert.Equal(t, 16, part1("obbvb"))
	assert.Equal(t, 30, part1("vbgyor"))
	assert.Equal(t, 35, part1("vvvvvv"))
}
