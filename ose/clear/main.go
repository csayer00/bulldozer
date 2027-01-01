package main

import (
	"fmt"
)

func main() {
	//Works on the VSCode terminal, dont know about bare metal
	fmt.Printf("\033[2J\033[H")
}