package main

import "fmt"

func array() {
	var name [3]string
	name[0] = "aryo"
	name[1] = "bimo"
	name[2] = "prakoso"

	fmt.Println(name[0])
	fmt.Println(name[1])
	fmt.Println(name[2])

	var values = [...]int{
		90, 80, 200, 205, 1023,
	}
	fmt.Println(len(values))
}
