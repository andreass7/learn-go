package main

import "fmt"

type Customer struct {
	Name, Address string
	Age           int
}

func (Customer Customer) sayHello(name string) {
	fmt.Println("Hello", name, "My Name is", Customer.Name)
}

func main() {
	var andre Customer

	andre.Name = "Andre"
	andre.Address = "Jakarta"
	andre.Age = 30

	Andreas := Customer{"Andreas", "Jakarta", 30}

	Ikan := Customer{
		Name:    "Ikan",
		Address: "Jakarta",
		Age:     30,
	}

	fmt.Println(andre.Name)
	fmt.Println(Andreas)
	fmt.Println(Ikan)

	Ikan.sayHello("Andre")
}
