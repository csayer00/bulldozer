// shutdown for bulldozer

package main

import (
	"fmt"
	"syscall"
)

func Pid() {
	pid, _, _ := syscall.Syscall(syscall.SYS_GETPID, 0, 0, 0)
    fmt.Println("shutdown is process: ", pid)
}

func main() {
	Pid()
	//Make a direct call to the kernel to shutdown. Since there is only REBOOT, we will have to use that
	rerr := syscall.Reboot(syscall.LINUX_REBOOT_CMD_POWER_OFF)
	//I know errors when powering off or rebooting are rare, but i think they can still happen
	if rerr != nil {
		fmt.Println("Oh no. We couldnt shut off the system. If you are running via the QEMU script, than you can kill this terminal. ", rerr)
	}
}