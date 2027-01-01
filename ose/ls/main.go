// ls for bulldozer

package main

import (
	"fmt"
	"os"
)

func main() {
    targ := os.Args[1]
	if targ == "" || len(targ) <= 0 {
		targ = "."
	}
	files, err := os.ReadDir(targ)
	if err != nil {
		//Doing raw kernel error output because its a good message that i dont need to edit
		fmt.Println(err)
		os.Exit(1)
	}

	for _, file := range files {
		fmt.Println(file.Name())
	}
}
