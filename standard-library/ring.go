package main

import (
	"container/ring"
	"fmt"
	"strconv"
)

func main() {
	data := ring.New(5)

	for r := 0; r < data.Len(); r++ {
		data.Value = "Value " + strconv.Itoa(r)
		data = data.Next()
	}

	data.Do(func(a any) {
		fmt.Println(a)
	})
}