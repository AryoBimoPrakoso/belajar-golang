package main

import (
	"bufio"
	"os"
)

func main() {
	writer := bufio.NewWriter(os.Stdout)
	_, _= writer.WriteString("Hello world\n")
	_, _= writer.WriteString("Bulan ini dapet offering letter")
	writer.Flush()
}