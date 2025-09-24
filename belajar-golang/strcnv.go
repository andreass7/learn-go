package main

import (
	"fmt"
	"strconv"
)

func main() {
	result, err := strconv.ParseBool("false") //konversi ke bool
	if err != nil {
		fmt.Println("error", err.Error())
	} else {
		fmt.Println(result)
	}
	resultInt, err := strconv.Atoi("1000") //konversi ke int
	if err != nil {
		fmt.Println("error", err.Error())
	} else {
		fmt.Println(resultInt)
	}

	binary := strconv.FormatInt(999, 2) // format ke binary
	fmt.Println(binary)

	stringInt := strconv.Itoa(1000) // format ke string
	fmt.Println(stringInt)
}
