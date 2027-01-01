package main

import (
	"fmt"
	"syscall"
)

func Pid() {
	pid, _, _ := syscall.Syscall(syscall.SYS_GETPID, 0, 0, 0)
    fmt.Println("clear is proccess: ", pid)
}

func main() {
	Pid()
	//Works on the VSCode terminal, dont know about bare metal
	fmt.Printf("\033[2J\033[H")
}