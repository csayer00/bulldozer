// help for bulldozer

package main

import (
	"fmt"
	"syscall"
)

func Pid() {
	pid, _, _ := syscall.Syscall(syscall.SYS_GETPID, 0, 0, 0)
    fmt.Println("help is process: ", pid)
}

func main() {
	Pid()
	fmt.Printf("Commands:\n")
	fmt.Println("credits: Shows the credits")
	fmt.Println("shutdown: Powers off the system by calling Go syscall.Reboot(syscall.LINUX_REBOOT_CMD_POWER_OFF)")
	fmt.Println("reboot: Reboots the system using the same function as shutdown uses but with a diff argument")
	fmt.Println("clear: Clears the screen. Currently works on QEMU -nographic but no idea about bare metal")
	fmt.Println("help: Display this menu")
	fmt.Println("ls: glibc ls but with no parameters. In its current state, it can only list files from a directory and no special stuff.")
}