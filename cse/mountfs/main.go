// actual filesystem root for bulldozer.
// gonna try and make code more readable and os more usable, so that explains name

package main

import (
	"fmt"
	"os"
	"syscall"
)

func main() {
	if len(os.Args) < 4 {
		fmt.Println("MountFS: Too less parameters. Usage: mountfs <device> <mountpoint> <filesystem>")
	}
	fmt.Println("MountFS: Mounting parition")
	if err := syscall.Mount(os.Args[1], os.Args[2], os.Args[3], 0, ""); err != nil {
	    fmt.Println("MountFS: Mounting failed.", err)
	}
	fmt.Println("MountFS: Mounted")
}

// mount tests:
// mountfs /dev/sda1 /mounttest ext4
// 