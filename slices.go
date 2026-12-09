package main

import "fmt"

func Slices() {
	days := [...]string{"Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"}
	// ini kan biar ambil sabtu ke minggu, soalnya ambil dari index 5 seterusnya
	daySlice1 := days[5:]
	daySlice1[0] = "Sabtu Baru"
	daySlice1[1] = "Minggu Baru"

	daySlice2 := append(daySlice1, "Libur Baru")
	daySlice2[0] = "Sabtu Dayslice 2"

	fmt.Println(daySlice1)
	fmt.Println(daySlice2)
	fmt.Println(days)

	newSlices1 := make([]string, 2,5)
	newSlices1[0] = "Aryo"
	newSlices1[1] = "Aryo"
	fmt.Println(newSlices1)

	newSlices2 := append(newSlices1, "Aryo")
	fmt.Println(newSlices2)
	fmt.Println(len(newSlices2))
	fmt.Println(cap(newSlices2))

	newSlices2[0] = "Bimo"
	fmt.Println(newSlices2)

	fromSlice := days[:]
	toSlice := make([]string, len(days), cap(days))

	copy(toSlice, fromSlice)

	fmt.Println("ini from slice", fromSlice)
	fmt.Println("ini to slice", toSlice)

	iniArray := [...]int{1,2,3,4}
	iniSlice := []int{1,2,3,4}

	fmt.Println(iniArray)
	fmt.Println(iniSlice)
}
