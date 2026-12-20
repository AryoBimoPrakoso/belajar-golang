package main

import (
	"fmt"
	"sort"
)

type User struct {
	Name string
	Age  int
}

type UserSlice []User

// harus bikin kontrak dulu untuk menggunakan sort
func (s UserSlice) Len() int {
	return len(s)
}

func (s UserSlice) Less(i, j int) bool {
	return s[i].Age < s[j].Age
}

// tuker posisi
func (s UserSlice) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}

func main() {
	users := []User{
		{"aryo", 30},
		{"bimo", 10},
		{"prakoso", 20},
	}

	sort.Sort(UserSlice(users))
	fmt.Println(users)
}