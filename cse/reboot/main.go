// reboot for bulldozer

package main

import (
	"fmt"
	"syscall"
)

func main() {
	rerr := syscall.Reboot(syscall.LINUX_REBOOT_CMD_RESTART)
	if rerr != nil {
		fmt.Println("Oh no. We couldnt reboot the system. If you are running via the QEMU script, than you can kill this terminal. ", rerr)
	}
}