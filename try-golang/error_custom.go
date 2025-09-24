package main

import "fmt"

type Validation struct {
	Message string
}

func (v *Validation) Error() string {
	return v.Message
}

type NotFoundError struct {
	Message string
}

func (n *NotFoundError) Error() string {
	return n.Message
}

func saveDate(id string, data any) error {
	if id == "" {
		return &Validation{"ID cannot be empty"}
	}

	if id != "eko" {
		return &NotFoundError{"Data not found"}
	}

	//oke
	return nil
}

func main() {
	err := saveDate("eko", nil)
	if err != nil {
		// tidak terjadi error
		if Validation, ok := err.(*Validation); ok {
			fmt.Println("validation error", Validation.Error())
		} else if NotFoundError, ok := err.(*NotFoundError); ok {
			fmt.Println("not found error", NotFoundError.Error())
		} else {
			fmt.Println("Unkown error", err.Error())
		}

	} else {
		// sukses
		fmt.Println("Sukses")
	}
}
