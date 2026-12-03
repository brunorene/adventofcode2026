package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart2(t *testing.T) {
	assert.Equal(t, 32, part2("rybryb"))
	assert.Equal(t, 33, part2("vrvbvg"))
	assert.Equal(t, 55, part2("groovyyoyo"))
	assert.Equal(t, 103, part2("roygbvroygbvroygbv"))
}
