package main

import (
	"bulldozer/lib/libshapt"
	"fmt"
	"os"
	"os/exec"
)

func main() {
	os.Setenv("PATH", "/bin")
	shdb := libshapt.Initialize("bdsh")
	for {
		cout := libshapt.Runsh(shdb)
		// I think interrupt keys we will handle by either initializing a TTY (not doing that now) or having a water thingy
		// on a different thread
		c := exec.Command(cout[0], cout[1:]...)
		c.Stdin = os.Stdin
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		if err := c.Run(); err!=nil {
			fmt.Println(err)
		}
	}
}
