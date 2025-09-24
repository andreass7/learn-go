package main

import (
	"fmt"
	"try-golang/database"
	_ "try-golang/internal"
)

func main() {
	fmt.Println(database.GetDatabase())
}
