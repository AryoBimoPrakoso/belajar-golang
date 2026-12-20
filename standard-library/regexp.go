package main

import (
	"fmt"
	"regexp"
)

func main() {
	regex := regexp.MustCompile(`a([a-z])o`)
	
	fmt.Println(regex.MatchString("abo"))
	fmt.Println(regex.MatchString("aro"))
	fmt.Println(regex.MatchString("aRo"))

	fmt.Println(regex.FindAllString("abp abo aro ayo aio aso ajo aio", 10))
}