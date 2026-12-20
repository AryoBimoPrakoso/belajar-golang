package main

import (
	"errors"
	"fmt"
)

var (
	validationError = errors.New("Validation ERROR")
	notFoundError   = errors.New("Not found ERROR")
)

func EEROR(id string) error {
	if id == "" {
		return validationError
	}

	if id != "abp" {
		return notFoundError
	}

	return nil
}

func main() {
	err := EEROR("abp")
	if err != nil {
		if errors.Is(err, validationError) {
			fmt.Println("validation error")
		} else if errors.Is(err, notFoundError){
			fmt.Println("Not found error")
		} else {
			fmt.Println("unknown error")
		}
	} else {
		fmt.Println("id dikenali")
	}
}

