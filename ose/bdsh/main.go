package main

import (
	"bulldozer/lib/libshapt"
	"fmt"
	"os"
	"os/exec"
)

func main() {
	fmt.Println("bdsh started")
	// PATH is where it looks for apps/executabes
	os.Setenv("PATH", "/bin:/sbin")
	for {
		// Get working dir
		wd, err := os.Getwd()
		if err != nil {
			fmt.Println(err)
		}
		cout := libshapt.Runsh("bdsh", wd)
		// I think interrupt keys we will handle by either initializing a TTY (not doing that now) or having a water thingy
		// on a different thread
		if cout[0] == "cd" {
			dest := cout[1]
			if dest == "" {
				dest = "/"
			}
			if err := os.Chdir(dest); err != nil {
				fmt.Println("cd:", err)
			}
		}
		fmt.Printf("Debug params %q\n", cout)
		c := exec.Command(cout[0], cout[1:]...)
		c.Stdin = os.Stdin
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		if err := c.Run(); err!=nil {
			fmt.Println("Command failed with", err)
		}
	}
}
