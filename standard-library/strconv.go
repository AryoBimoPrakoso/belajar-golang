package main

import (
	"fmt"
	"strconv"
)

func main() {
	result, err := strconv.ParseBool("true");
	if err != nil {
		fmt.Println("error", err.Error())
	} else {
		fmt.Print(result, "\n")
	}
	
	resultInt, err := strconv.Atoi("1000000000");
	if err != nil {
		fmt.Println("error", err.Error())
	} else {
		fmt.Print(resultInt, "\n")
	}

	// misal ingin tau binary dari angka 
	binary := strconv.FormatInt(999, 2)
	fmt.Println(binary)

	// ke string
	stringInt := strconv.Itoa(999)
	fmt.Println(stringInt) 

}