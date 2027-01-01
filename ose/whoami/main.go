// whoami for bulldozer

package main

import (
	"fmt"
	"os"
	"syscall"
)

func Pid() {
	pid, _, _ := syscall.Syscall(syscall.SYS_GETPID, 0, 0, 0)
    fmt.Println("whoami is process:", pid)
}

func main() {
	Pid()
	user := os.Getuid()
	fmt.Println(user)
}