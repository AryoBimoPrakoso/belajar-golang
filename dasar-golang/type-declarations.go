package main

import "fmt"

func typeDeclarations() {
	type NoKTP string
	var ktpGweh NoKTP = "123456789"

	var contoh string = "987654321"
	var contohKtp NoKTP = NoKTP(contoh)

	fmt.Println(ktpGweh)
	fmt.Println(contohKtp)
}
