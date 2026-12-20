package main

import (
	"fmt"
	"time"
)

func main() {
	now := time.Now()
	fmt.Println(now.Local())

	utc := time.Date(2009, time.August, 17, 0, 0, 0, 0, time.UTC)
	fmt.Println(utc)

	formatter := "2006-01-02 15:04:05"

	value := "2026-12-15 10:10:10"
	valuedTime, err := time.Parse(formatter, value)
	if err != nil {
		fmt.Println("lah error", err.Error())
	} else {
		fmt.Println(valuedTime)
	}

	fmt.Println(valuedTime.Date())
	fmt.Println(valuedTime.Year())
}
