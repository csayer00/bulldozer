// help for bulldozer

package main

import (
	"fmt"
)

func main() {
	fmt.Printf("Commands:\n")
	fmt.Println("credits: Shows the credits")
	fmt.Println("shutdown: Powers off the system by calling Go syscall.Reboot(syscall.LINUX_REBOOT_CMD_POWER_OFF)")
	fmt.Println("reboot: Reboots the system using the same function as shutdown uses but with a diff argument")
	fmt.Println("clear: Clears the screen. Currently works on QEMU -nographic but no idea about bare metal")
	fmt.Println("help: Display this menu")
	fmt.Println("ls: List files and folders in current working directory")
	fmt.Println("cd: Change working directory")
	fmt.Println("mkdir: Make a directory")
	fmt.Println("pwd: Print current working directory")
	fmt.Println("rm: Remove a file or folder. Currently cannot remove a folder which has data in it")
	fmt.Println("touch: Create a file")
	fmt.Println("whoami: Print user ID (its probably gonna be 0 since there is no login/tty yet)")
}