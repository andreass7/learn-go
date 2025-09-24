package main

import "fmt"

// var argumens
// func sumAll(nums ...int) int {
// 	total := 0

// 	for _, nums := range nums {
// 		total += nums
// 	}
// 	return total
// }

// slice
func sumAll(nums []int) int {
	total := 0

	for _, nums := range nums {
		total += nums
	}
	return total
}

func main() {
	// fmt.Println(sumAll(10, 10, 10, 10))
	// fmt.Println(sumAll(5, 5, 5, 5))

	fmt.Println(sumAll([]int{10, 10, 10, 10}))
	fmt.Println(sumAll([]int{5, 5, 5, 5}))
}
