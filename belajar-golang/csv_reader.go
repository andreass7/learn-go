package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

func main() {
	csvString := "Andreas ADi Prasetyo\n" +
		"Ikan Goreng\n" +
		"Kucing\n" +
		"Kucing, Kucing, Kucing\n"
	reader := csv.NewReader(strings.NewReader(csvString))

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		fmt.Println(record)
	}
}
