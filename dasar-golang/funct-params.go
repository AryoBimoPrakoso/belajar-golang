package main

import "fmt"

type Filter func(string) string

func helloWithFilter(name string, filter Filter) {
	fmt.Println("Hello", filter(name))
}

func filterHello(name string) string {
	if name == "babi lu" {
		return "ga asik"
	} else {
		return name
	}
}

func main() {
	helloWithFilter("Aryo", filterHello)

	filter := filterHello
	helloWithFilter("babi lu", filter)
}