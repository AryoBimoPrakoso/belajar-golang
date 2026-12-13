package main
import (
	"fmt"
	"belajar-golang/database"
	_ "belajar-golang/internal"
)

func main() {
	fmt.Println(database.GetDB())
}