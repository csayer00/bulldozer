// whoami for bulldozer

package main

import (
	"fmt"
	"os"
)

func main() {
	user := os.Getuid()
	fmt.Println(user)
}