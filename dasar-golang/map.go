package main

import "fmt"

func Map() {
	person := map[string]string{
		"name":    "aryo",
		"address": "jakarta",
	}

	fmt.Println(person["name"])
	fmt.Println(person["address"])
	fmt.Println(person)

	book := make(map[string]string)
	book["title"] = "Seni Memaafkan"
	book["author"] = "Aryo"
	book["wrong"] = "upss"

	fmt.Println(book)
	delete(book, "wrong")
	fmt.Println(book)
}