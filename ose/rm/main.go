// rm for bulldozer

package main

import (
	"fmt"
	"os"
	"syscall"
)

func Pid() {
	pid, _, _ := syscall.Syscall(syscall.SYS_GETPID, 0, 0, 0)
    fmt.Println("rm is process:", pid)
}

func main() {
	Pid()
	if os.Args[1] == "" {
		fmt.Println("Name of file or directory to delete missing.")
		os.Exit(1)
	}
	err := os.Remove(os.Args[1])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}