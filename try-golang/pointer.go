package main

import "fmt"

type Address struct {
	City, Province, Country string
}

func main() {
	// address1 := Address{"Bandung", "Jawa Barat", "Indonesia"}
	// address2 := address1 // copy value

	// address2.City = "Jakarta"

	// fmt.Println(address1) // tidak berubah
	// fmt.Println(address2)

	address1 := Address{"Bandung", "Jawa Barat", "Indonesia"}
	address2 := &address1 // pointer

	address2.City = "Jakarta"

	// address2 = &Address{"Yogyakarta", "Yogyakarta", "Indonesia"} // membuat pointer baru

	*address2 = Address{"Sampit", "Kalimantan Tengah", "Indonesia"} // mengubah semua value

	fmt.Println(address1)
	fmt.Println(address2)
}
