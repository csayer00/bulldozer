package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	fmt.Println("Welcome to bulldozer init")
	fmt.Println("Starting bdsh")
	c := exec.Command("/bin/bdsh")
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	if err := c.Run(); err!=nil {
		fmt.Println(err)
	}
}