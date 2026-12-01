package main

import (
	"os"
	// "fmt"
)

func main() {
	args := os.Args[1:]

	path := args[0]
	data := args[1]

	// if err := SaveData1(path, []byte(data)); err != nil {
	// 	panic(err)
	// }

	if err := SaveData2(path, []byte(data)); err != nil {
		panic(err)
	}
}
