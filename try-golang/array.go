package main

import "fmt"

func main() {
	// var a = [3]int{1, 2}
	// var a = [...]int{1, 2, 3, 4, 5, 5, 5, 1, 23, 12, 3, 123, 123}
	// fmt.Println(a)
	// fmt.Println(len(a))

	names := [...]string{"Andre", "Andreas", "ikan", "ayam", "kucing", "babi"}

	slice := names[4:6] // var slice []string = names[4:6]
	fmt.Println(slice)

	slice2 := names[:]
	fmt.Println(slice2)

	days := [...]string{"Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"}

	sliceDay := days[5:]
	fmt.Println(sliceDay)

	sliceDay3 := append(sliceDay, "Senin")
	fmt.Println(sliceDay3)

	sliceDay4 := append(sliceDay3, "Rabu", "Kamis")
	fmt.Println(sliceDay4)

	sliceDay[1] = "Mantap"
	fmt.Println(sliceDay)
	fmt.Println(days)

	var newSlice []string = make([]string, 2, 5)
	newSlice[0] = "Andreas"
	newSlice[1] = "Wijaya"
	// newSlice[2] = "Wijaya2" error harus pakai append
	fmt.Println(newSlice)
	fmt.Println(len(newSlice))
	fmt.Println(cap(newSlice))

	newSlice2 := append(newSlice, "Wijaya2")
	newSlice2[0] = "Andreas Handsome"
	fmt.Println(newSlice2)
	fmt.Println(newSlice)

	fromSlice := days[:]

	toSlice := make([]string, len(fromSlice), cap(fromSlice))

	copy(toSlice, fromSlice)
	fmt.Println(fromSlice)
	fmt.Println(days)

}
