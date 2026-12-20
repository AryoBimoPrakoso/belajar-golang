package main

import (
	"flag"
	"fmt"
)

func main() {
	host := flag.String("host", "localhost", "Put your db host")
	username := flag.String("username", "root", "Put your username")
	password := flag.String("password", "root", "Put your password")
	port := flag.Int("port", 0, "database port")

	flag.Parse()

	fmt.Println(*host, *username, *password, *port)
}

