package main

import "fmt"

func Switch() {
	name := "aryo"
	switch name {
	case "aryo":
		fmt.Println("namanya aryo")
	case "bimo":
		fmt.Println("ini namanya bimo")
	default:
		fmt.Println("nama belum ada")
	}

	switch length := len(name); length > 5 {
	case true :
		fmt.Println("panjang")
	case false :
		fmt.Println("yaudah")
	}
}
