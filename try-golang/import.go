package main

import (
	"fmt"
	"try-golang/helper"
)

func main() {
	result := helper.SayHello("Andreas")
	fmt.Println(result)

	fmt.Println(helper.AplicationName)
	// fmt.Println(helper.version) //tidak bisa diakses
	// fmt.Println(helper.sayGoodBye("Andreas")) //tidak bisa diakses
}
