package main

import "fmt"

type Filter func(string) string

func sayHello(name string, filter Filter) {
	filteredName := filter(name)
	fmt.Println("hello", filteredName)
}

func spamFilter(name string) string {
	if name == "anjing" {
		return "..."
	} else {
		return name
	}
}
func main() {
	sayHello("wow", spamFilter)

	filter := spamFilter
	sayHello("anjing", filter)
}
