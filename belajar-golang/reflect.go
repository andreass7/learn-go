package main

import (
	"fmt"
	"reflect"
)

type Sample struct {
	Name string `required:"true" max:"10"`
}

type Person struct {
	Name    string `required:"true" max:"10"`
	Address string `required:"true" max:"10"`
	Email   string `required:"true" max:"10"`
}

func readFile(value any) {
	valueType := reflect.TypeOf(value) // var valueType reflect.Type = reflect.TypeOf(value)
	fmt.Println("Type Names", valueType.Name())
	for i := 0; i < valueType.NumField(); i++ {
		var strucField reflect.StructField = valueType.Field(i)
		fmt.Println(strucField.Name, "with type", strucField.Type)

		fmt.Println(strucField.Tag.Get("required"))
		fmt.Println(strucField.Tag.Get("max"))
	}
}

func isValid(value any) (result bool) {
	result = true
	t := reflect.TypeOf(value)
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.Tag.Get("required") == "true" {
			data := reflect.ValueOf(value).Field(i).Interface()
			result = data != ""
			if result == false {
				return result
			}
		}
	}
	return result
}

func main() {
	readFile(Sample{"Andre"})
	readFile(Person{"", "", ""})

	person := Person{
		Name:    "Andre",
		Email:   "a@b.com",
		Address: "Jakarta",
	}

	fmt.Println(isValid(person))
}
