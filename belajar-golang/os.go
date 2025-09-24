package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args
	for _, args := range args {
		fmt.Println(args)
	}

	Hostname, err := os.Hostname()
	if err == nil {
		fmt.Println(Hostname)
	} else {
		fmt.Println(err)
	}
}
