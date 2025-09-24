package main

import "fmt"

type Addresss struct {
	City, Province, Country string
}

func main() {
	var alamat1 *Addresss = &Addresss{}
	// var alamat1 *Addresss = new(Addresss)
	var alamat2 *Addresss = alamat1

	alamat2.Country = "Indonesia"

	fmt.Println(alamat1)
	fmt.Println(alamat2)
}
