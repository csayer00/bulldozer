package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

func Pid() {
	pid, _, _ := syscall.Syscall(syscall.SYS_GETPID, 0, 0, 0)
    fmt.Println("Proccess: ", pid)
}

func main() {
	fmt.Println("Welcome to bulldozer init")
	Pid()
	fmt.Println("Starting bdsh")
	c := exec.Command("/bin/bdsh")
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	if err := c.Run(); err!=nil {
		fmt.Println(err)
	}
}