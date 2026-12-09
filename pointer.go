package main


type Address struct {
	City, Province, Country string
}

type Man struct {
	Name string
}

func (man *Man) Married() {
	man.Name = "Mr. " + man.Name
}

func changeToIndonesia(address *Address) {
	 address.Country = "indocihuy"
}

func main() {
	// address1 := Address{"jaktim", "jakarta", "indo"}
	// address2 := &address1 // pointer

	// address2.City = "bandung"
	// *address2 = Address{"depok", "depok", "depok"}
	// fmt.Println(address1)
	// fmt.Println(address2)
	// address3 := new(Address{"jaktim", "jaktim", "jaktim"})
	// fmt.Println(address3)
	// address1 := Address{}
	// changeToIndonesia(&address1)
	// fmt.Println(address1)
	// aryo := Man{"Aryo"}
	// aryo.Married()

	// fmt.Println(aryo.Name)
}