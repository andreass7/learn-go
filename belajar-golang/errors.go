package main

import (
	"errors"
	"fmt"
)

var (
	validationErrors = errors.New("validation errors")
	notFoundErrors   = errors.New("validation errors")
)

func GetById(id string) error {
	if id == "" {
		return validationErrors
	}
	if id != "andre" {
		return notFoundErrors
	}
	return nil
}

func main() {
	err := GetById("mantaps")
	if err != nil {
		if errors.Is(err, validationErrors) {
			fmt.Println("validation errors")
		} else if errors.Is(err, notFoundErrors) {
			fmt.Println("not found errors")
		} else {
			fmt.Println("other errors")
		}
	}

}
