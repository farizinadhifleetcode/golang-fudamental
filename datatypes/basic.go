package datatypes

func numeric() {
	var o byte = uint8(80)
	print(o)
}

func arr() {
	// array strictly
	var numbers [1]int
	numbers[0] = 10
}

func add() {
	a := 1
	for {
		a++
		if a == 10 {
			continue
		} else if a == 20 {
			break
		}
		a = a + 3
	}
}