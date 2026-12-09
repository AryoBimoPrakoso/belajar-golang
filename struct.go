package main

import "fmt"

type Customer struct {
	Name, Address string
	Age           int
}

// nih krn udah nempel sama struct bukan lagi func udah jadi method
func (customer Customer) sayhello(name string) {
	fmt.Println("Hello ", name, "my name is ", customer.Name)
}

func main() {
	aryo := Customer{Name: "aryo bimo"}
	aryo.sayhello("prakoso")

	bimo := Customer{Name: "aryooo cihuuy"}
	bimo.sayhello("agus")
}