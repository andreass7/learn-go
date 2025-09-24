package main

import "fmt"

type AAddresss struct {
	City, Province, Country string
}

func changeCountry(address *AAddresss) {
	address.Country = "Indonesia"
}

func main() {
	address := AAddresss{"Bandung", "Jawa Barat", "Jawa"}

	changeCountry(&address)

	fmt.Println(address)
}
