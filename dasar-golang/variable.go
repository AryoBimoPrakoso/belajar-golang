package main

import "fmt"

func Variables() {

	name := "Aryo Bimo Prakoso"
	fmt.Println(name)

	name = "Prakoso Aryo Bimo"
	fmt.Println(name)

	var (
		firstName = "Aryo"
		middleName = "Bimo"
		lastName = "Prakoso"
	)

	fmt.Println(firstName)
	fmt.Println(middleName)
	fmt.Println(lastName)
}
