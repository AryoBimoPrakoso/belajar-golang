package main

import "fmt"

func FOR() {
	counts := 1

	for counts <= 10 {
		fmt.Println(counts)
		counts++
	}

	for countss := 1; countss <= 10; countss++ {
		fmt.Println("cihuy", countss)
	}

	names := []string{"Aryo", "Bimo", "Prakoso"}
	for i := 0; i < len(names); i++ {
		fmt.Println(names[i])
	}

	for index, name := range names {
		fmt.Println("index", index, "=", name)
	}
	for _, name := range names {
		fmt.Println(name)
	}
}
