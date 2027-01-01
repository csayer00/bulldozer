// cd for bulldozer
// for this to be something to work on bdsh needs a directory shower implementation

package main

import (
	"fmt"
	"syscall"
)

func Pid() {
	pid, _, _ := syscall.Syscall(syscall.SYS_GETPID, 0, 0, 0)
    fmt.Println("cd is process:", pid)
}

func main() {
	fmt.Println("Not implemented yet.")
}