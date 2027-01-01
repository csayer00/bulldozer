// touch for bulldozer
// currently it requires a full path, thatll maybe change later

package main

import (
	"fmt"
	"syscall"
)

func Pid() {
	pid, _, _ := syscall.Syscall(syscall.SYS_GETPID, 0, 0, 0)
    fmt.Println("touch is process:", pid)
}

func main() {
	Pid()
	fmt.Println("Not implemented yet.")
}
