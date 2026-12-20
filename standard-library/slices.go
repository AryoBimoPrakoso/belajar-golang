package main

import (
	"fmt"
	"slices"
)

func main() {
	names := []string{"aryo", "bimo", "prakoso"}
	values := []int{1, 2, 3}

	fmt.Println(slices.Min(names))
	fmt.Println(slices.Min(values))
	fmt.Println(slices.Max(names))
	fmt.Println(slices.Max(values))
	fmt.Println(slices.Contains(names, "aryo"))
	fmt.Println(slices.Index(names, "aryo"))
}