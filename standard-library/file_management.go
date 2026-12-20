package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func createNewFile(name string, message string) error {
	file, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		return err
	}
	defer file.Close()
	file.WriteString(message)
	return nil
}

func readFile (name string) (string, error) {
	// buka filenya
	file, err := os.OpenFile(name, os.O_RDONLY, 0666)
	if err != nil {
		return "",err
	}
	defer file.Close()
	
	// membaca filenya
	reader := bufio.NewReader(file)
	var message string
	for {
		line, _, err := reader.ReadLine()
		if err == io.EOF {
			break
		}
		message += string(line)
	}
	return message, nil
}

func addToFile(name string, message string) error {
	file, err := os.OpenFile(name, os.O_RDWR|os.O_APPEND, 0666)
	if err != nil {
		return err
	}
	defer file.Close()
	file.WriteString(message)
	return nil
}

func main() {
	// createNewFile("hihu.log", "this is sample log")
	result, _ := readFile("hihu.log")
	fmt.Println(result)
	addToFile("hihu.log", "\nini baru ditambahin")
}