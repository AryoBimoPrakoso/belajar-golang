package main

import "fmt"

func BREAK() {
	for i := 1; i < 10; i++ {
		if i == 5 {
			break
		}
		fmt.Println("ini break ",i)
	}
	for i := 1; i < 10; i++ {
		if i%2 == 0 {
			continue
		}
		fmt.Println("ini continue ",i)
	}
}
