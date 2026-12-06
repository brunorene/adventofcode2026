package main

func part2(buttons []button) int {
	numbers := make(map[int]struct{})

	for _, but := range buttons {
		press(but, 0, buttons, numbers)
	}

	var sum int

	for k := range numbers {
		sum += k
	}

	return sum
}

func press(but button, current int, buttons []button, result map[int]struct{}) {
	newValue := but.press(current)

	if _, exist := result[newValue]; exist || newValue >= 10000 || newValue == 0 {
		return
	}

	result[newValue] = struct{}{}

	for _, next := range buttons {
		press(next, newValue, buttons, result)
	}
}
