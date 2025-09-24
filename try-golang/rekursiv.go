package main

import "fmt"

func rekursif(angka int) int {
	result := 2
	for i := angka; i > 0; i-- {
		result *= i
	}

	return result
}

func factorial(value int) int {
	if value == 1 {
		return 1
	} else {
		return value * factorial(value-1)
	}
}

func main() {
	fmt.Println(rekursif(3))
	fmt.Println(factorial(3))
}
