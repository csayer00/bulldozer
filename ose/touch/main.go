// touch for bulldozer
// currently it requires a full path, thatll maybe change later

package main

import (
	"fmt"
	"os"
	"syscall"
)

func Pid() {
	pid, _, _ := syscall.Syscall(syscall.SYS_GETPID, 0, 0, 0)
    fmt.Println("touch is process:", pid)
}

func main() {
	Pid()
	if os.Args[1] == "" {
		fmt.Println("Name of file to create missing.")
		os.Exit(1)
	}
	file, err := os.Create(os.Args[1])
	if err != nil {
		fmt.Println(err)
	}
	defer file.Close()
}
