package main

import "fmt"

type ValidationError struct {
	Message string
}

func (v *ValidationError) Error() string {
	return v.Message
}

type NotFoundError struct {
	Message string
}

func (n *NotFoundError) Error() string {
	return n.Message
}

func SaveData(id string, data any) error {
	if id == "" {
		return &ValidationError{"validation error bray"}
	}

	if id != "aryo" {
		return &NotFoundError{"kagak ada bre"}
	}

	return nil
}

func main() {
	err := SaveData("aryo", nil)
	if err != nil {
		// if validationError, ok := err.(*ValidationError); ok {
		// 	fmt.Println("validation error", validationError.Error())
		// } else if notFoundError, ok := err.(*NotFoundError); ok {
		// 	fmt.Println("not found err", notFoundError.Error())
		// } else {
		// 	fmt.Println("unknown error", err.Error())
		// }
		switch finalError := err.(type) {
		case *ValidationError:
			fmt.Println("validation error", finalError.Error())
		case *NotFoundError:
			fmt.Println("not found error", finalError.Error())
		default:
			fmt.Println("unknown error", finalError.Error())
		}
	} else {
		fmt.Println("bisa nih")
	}

}
