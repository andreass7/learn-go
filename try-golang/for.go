package main

import "fmt"

func main() {
	counter := 1

	for counter <= 10 {
		fmt.Println("*", counter)
		counter++
	}

	for counter := 1; counter <= 10; counter++ {
		fmt.Println("*")
	}

	name := []string{"Andre", "ikan"}
	for i := 0; i < len(name); i++ {
		fmt.Println(name[i])
	}

	// for ranges
	for index, name := range name {
		fmt.Println("Index", index, "=", name)
	}

	for _, name := range name {
		fmt.Println(name)
	}

	n := 5
	m := 5
	for i := 1; i <= n; i++ {
		for j := 1; j <= i; j++ {
			fmt.Print("*")
		}
		fmt.Println()
	}
	for k := 5; k <= m; k-- {
		for l := 5; l <= k; l-- {
			fmt.Print("*")
		}
		fmt.Println()
	}
}
