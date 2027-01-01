// mkdir for bulldozer
// required full path currently, same as touch

package main

import (
	"fmt"
	"os"
	"syscall"
)

func Pid() {
	pid, _, _ := syscall.Syscall(syscall.SYS_GETPID, 0, 0, 0)
    fmt.Println("mkdir is process:", pid)
}

func main() {
	Pid()
	if os.Args[1] == "" {
		fmt.Println("Name of directory to create missing.")
		os.Exit(1)
	}
	err := os.Mkdir(os.Args[1], 0755)
	if err != nil {
		fmt.Println(err)
	}
}