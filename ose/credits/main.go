// credits for who made bulldozer
// aka me

package main

import (
	"fmt"
	"syscall"
)

func Pid() {
	pid, _, _ := syscall.Syscall(syscall.SYS_GETPID, 0, 0, 0)
    fmt.Println("credits is proccess: ", pid)
}

func main() {
  Pid()
  fmt.Println("bulldozer - a small linux os made in go by cary sayer.")
  fmt.Println("libs used are libshapt and maybe later libsppkg")
  fmt.Println("libs used also made in go by cary sayer.")
}
