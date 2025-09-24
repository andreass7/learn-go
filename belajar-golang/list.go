package main

import (
	"container/list"
	"fmt"
)

func main() {
	data := list.New()

	data.PushBack(1)
	data.PushBack("Andre")
	data.PushBack("Handsome")

	var head *list.Element = data.Front()
	// head.Next()
	fmt.Println(head.Value)

	next := head.Next()
	fmt.Println(next.Value)

	next = next.Next()
	fmt.Println(next.Value)

	for e := data.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}
}
