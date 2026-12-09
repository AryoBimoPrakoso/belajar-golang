package main

func getHello(name string) string {
	return "Hello " + name
}


// return multiple values
func fullName() (string, string) {
	return "Aryo", "Bimo"
}

func getCompleteName() (firstName, middleName, lastName string) {
	firstName = "Aryo"
	middleName = "Bimo"
	lastName = "Prakoso"
	return firstName, middleName, lastName
}

