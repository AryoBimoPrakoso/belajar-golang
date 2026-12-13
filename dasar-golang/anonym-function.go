package main

import "fmt"

type Blacklist func(string) bool

func registerName(name string, blacklist Blacklist) {
	if blacklist(name) {
		fmt.Println("You are blocked", name)
	} else {
		fmt.Println("Welcome cuy", name)
	}
}

func main() {
	blacklist := func(name string) bool {
		return name == "anjing"
	}
	registerName("aryo", blacklist)
	registerName("anjing", blacklist)
}