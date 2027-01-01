// mkdir for bulldozer
// required full path currently, same as touch

package main

import (
	"fmt"
	"syscall"
)

func Pid() {
	pid, _, _ := syscall.Syscall(syscall.SYS_GETPID, 0, 0, 0)
    fmt.Println("mkdir is process:", pid)
}

func main() {
	Pid()
	fmt.Println("Not implemented yet.")
}