package main

import "fmt"

func logging() {
	fmt.Println("selesai memanggil func")
}

func runApp(err bool) {
	defer endApp()
	if err{
		panic("woi error")
	}
}

func endApp() {
	fmt.Println("end app")
	msg := recover()
	fmt.Println("terjadi error", msg)
	// 
	
}

func main() {
	runApp(true)
}