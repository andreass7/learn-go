package main

import "fmt"

type Blacklist func(string) bool

func registerUser(name string, blacklist Blacklist) {
	if blacklist(name) {
		fmt.Println("You are blocked", name)
	} else {
		fmt.Println(name, "Welcome")
	}
}

func main() {
	balcklist := func(name string) bool {
		return name == "admin"
	}
	registerUser("andi", balcklist)

	registerUser("andre", func(name string) bool {
		return name == "admin"
	})
}
