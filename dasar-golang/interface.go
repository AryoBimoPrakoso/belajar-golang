package main

import "fmt"

type HasName interface {
	// method bukan field, bisa tambah paramter
	GetName() string
}

type Person struct {
	Name string
}

type Animal struct {
	Name string
}

func (person Person) GetName() string {
	return person.Name
}

func (animal Animal) GetName() string {
	return animal.Name
}

func SayHello(value HasName) {
	fmt.Println("Hello", value.GetName())
}

func main() {
	// harus ngikutin kontraknya, otomatis udah terdetek interface
	person := Person{Name: "Aryo"}
	SayHello(person)

	animal := Animal{Name: "Anjing"}
	SayHello(animal)
}
