// touch for bulldozer
// currently it requires a full path, thatll maybe change later

package main

import (
	"fmt"
	"os"
)

func main() {
	if os.Args[1] == "" {
		fmt.Println("Name of file to create missing.")
		os.Exit(1)
	}
	file, err := os.Create(os.Args[1])
	if err != nil {
		fmt.Println(err)
	}
	defer file.Close()
}
