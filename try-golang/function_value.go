package main

import "fmt"

func goodBye(name string) string {
	return "Good Bye " + name
}
func main() {
	// contoh := goodBye("Andreas")
	// fmt.Println(contoh)
	contoh := goodBye
	fmt.Println(contoh("Andreas"))
}
