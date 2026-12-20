package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(strings.Contains("aryo", "o"))
	fmt.Println(strings.Split("aryo", " "))
	fmt.Println(strings.ToLower("ARYO"))
	fmt.Println(strings.ToUpper("aryo"))
	fmt.Println(strings.Trim("     aryo    ", " "))
	fmt.Println(strings.ReplaceAll("ayro oyra aryo aory", "oyra", "aryo"))

}