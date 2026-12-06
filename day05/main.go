package main

import (
	"fmt"
	"strconv"
	"strings"
)

// [/3] [1->9] [oct] [*5] [2] [0->9] [3] [bksp] [*9]
func buttons() []button {
	return []button{div{3}, repl{"1", "9"}, oct{}, mul{5}, appd{2}, repl{"0", "9"}, appd{3}, bksp{}, mul{9}}
}

func main() {
	println("part 1:", part1(buttons()))
	println("part 2:", part2(buttons()))
}

type button interface {
	press(val int) int
	output() string
}

type div struct{ val int }
type repl struct{ old, new string }
type oct struct{}
type mul struct{ val int }
type appd struct{ val int }
type bksp struct{}

func (d div) press(val int) int {
	return val / d.val
}

func (d div) output() string {
	return fmt.Sprintf("[/%d]", d.val)
}

func (r repl) press(val int) int {
	str := strings.ReplaceAll(
		strconv.FormatInt(int64(val), 10), r.old, r.new)

	newVal, _ := strconv.Atoi(str)

	return newVal
}

func (r repl) output() string {
	return fmt.Sprintf("[%s->%s]", r.old, r.new)
}

func (oct) press(val int) int {
	newVal, _ := strconv.Atoi(strconv.FormatInt(int64(val), 8))

	return newVal
}

func (oct) output() string {
	return "[oct]"
}

func (m mul) press(val int) int {
	return val * m.val
}

func (m mul) output() string {
	return fmt.Sprintf("[*%d]", m.val)
}

func (a appd) press(val int) int {
	num, _ := strconv.Atoi(fmt.Sprintf("%d%d", val, a.val))

	return num
}

func (a appd) output() string {
	return fmt.Sprintf("[%d]", a.val)
}

func (a bksp) press(val int) int {
	str := strconv.FormatInt(int64(val), 10)

	cutRight := str[0 : len(str)-1]

	num, _ := strconv.Atoi(cutRight)

	return num
}

func (bksp) output() string {
	return "[bksp]"
}
