// reboot for bulldozer

package main

import (
	"fmt"
	"syscall"
)

func Pid() {
	pid, _, _ := syscall.Syscall(syscall.SYS_GETPID, 0, 0, 0)
    fmt.Println("reboot is proccess: ", pid)
}

func main() {
	Pid()
	rerr := syscall.Reboot(syscall.LINUX_REBOOT_CMD_RESTART)
	if rerr != nil {
		fmt.Println("Oh no. We couldnt reboot the system. If you are running via the QEMU script, than you can kill this terminal. ", rerr)
	}
}