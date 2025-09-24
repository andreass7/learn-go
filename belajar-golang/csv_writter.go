package main

import (
	"encoding/csv"
	"os"
)

func main() {
	writer := csv.NewWriter(os.Stdout)

	_ = writer.Write([]string{"Andreas", "Ikan", "Goreng"})
	_ = writer.Write([]string{"Cumi", "Minum", "Makan"})
	_ = writer.Write([]string{"Makan", "sawah", "enak"})

	writer.Flush()
}
