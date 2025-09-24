package main

import "fmt"

func main() {
	name := "andreas"

	if name == "andre" {
		fmt.Println("hello andre")
	}
	fmt.Println("haha")

	if length := len(name); length > 5 {
		fmt.Println("terlalu panjang")
	} else {
		fmt.Println("betul")
	}

	switch name {
	case "andre":
		fmt.Println("hello andre")
	case "andreas":
		fmt.Println("hello andreas")
	default:
		fmt.Println("hello")
	}

	switch length := len(name); length > 5 {
	case true:
		fmt.Println("terlalu panjang")
	case false:
		fmt.Println("pas")
	}
}
