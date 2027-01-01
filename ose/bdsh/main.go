package main

import (
	"bulldozer/lib/libshapt"
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

func Pid() {
	pid, _, _ := syscall.Syscall(syscall.SYS_GETPID, 0, 0, 0)
    fmt.Println("bdsh is proccess:", pid)
}

func main() {
	Pid()
	
	// Get working dir
	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
	}

	os.Setenv("PATH", "/bin:/sysbin")
	shdb := libshapt.Initialize("bdsh", wd)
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
