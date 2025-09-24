package main

import "fmt"

type Man struct {
	Name string
}

func (man *Man) Married() {
	man.Name = "Mr." + man.Name
}

func main() {
	andre := Man{"Andreas"}
	andre.Married()
	fmt.Println(andre.Name)
}
