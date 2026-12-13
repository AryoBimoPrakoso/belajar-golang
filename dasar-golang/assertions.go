package main

import "fmt"

func random() any {
	return true
}

func main() {
	result := random()
	switch value := result.(type) {
	case string:
		fmt.Println("ini string", value)
	case int:
		fmt.Println("ini interger", value)
	default:
		fmt.Println("unknown", value)
	}
}