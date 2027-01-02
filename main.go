package main

import (
	"fmt"
	"os"

	// "os/exec"
	"syscall"
	"time"
)

func handleerr(part string, err error) {
	if err != nil {
		fmt.Println("bdi-stage1+err:", part, err)
		time.Sleep(100* time.Second)
		syscall.Reboot(syscall.LINUX_REBOOT_CMD_POWER_OFF)
	}
} 

func main() {
	fmt.Println("bulldozer init stage 1 (bdi-stage1) has been started")
	fmt.Println("bdi-stage1: Now mounting /proc")
	if err := syscall.Mount("proc", "/proc", "proc", 0, ""); err != nil {
	    fmt.Println("bdi-stage1+err: Mounting /proc failed:", err)
	}
	fmt.Println("bdi-stage1: Mounted /proc")
	fmt.Println("bdi-stage1: Now mounting /sys")
	if err := syscall.Mount("sysfs", "/sys", "sysfs", 0, ""); err != nil {
	    fmt.Println("bdi-stage1+err: Mounting /sys failed:", err)
	}
	fmt.Println("bdi-stage1: Mounted /sys")
	fmt.Println("bdi-stage1: Now mounting /dev")
	if err := syscall.Mount("devtmpfs", "/dev", "devtmpfs", 0, ""); err != nil {
	    fmt.Println("bdi-stage1+err: Mounting /dev failed:", err)
	}
	fmt.Println("bdi-stage1: Mounted /dev")

	fmt.Println("bdi-stage1: Now mounting root (/)")
	handleerr("Make temp root dir", os.MkdirAll("/tmproot", 0755))
	handleerr("Mount temp root", syscall.Mount("/dev/sda1", "/tmproot", "ext4", 0, ""))
	for _, d := range []string{"/proc", "/sys", "/dev"} {
		handleerr("make directory "+d, os.MkdirAll("/newroot"+d, 0755))
		handleerr("move directory "+d, syscall.Mount(d, "/newroot"+d, "", syscall.MS_MOVE, ""))
	}
	handleerr("change directory", os.Chdir("/tmproot"))
	handleerr("move root fs", syscall.Mount(".", "/", "", syscall.MS_MOVE, ""))
	handleerr("change root", syscall.Chroot("."))
	handleerr("change directory to /", os.Chdir("/"))
	handleerr("exec", syscall.Exec("/sbin/init", []string{"/sbin/init"}, os.Environ()))
	
	// fmt.Println("bdi-stage1: Starting tty0")
	// time.Sleep(1 * time.Second)
	// tty, err := os.OpenFile("/dev/tty1", os.O_RDWR, 0)
	// if err != nil {
	// 	fmt.Println("bdi+warn: Failed to open tty1. Using /dev/console and continuing")
	// }
	// if f, err := os.OpenFile("/dev/tty1", os.O_RDWR, 0); err != nil {
    // 	fmt.Println("bdi-stage1+err: tty not active or not running.", err)
	// } else {
    // 	f.Close()
    // 	fmt.Println("bdi-stage1: tty comfirmed running")
	// }
	// fmt.Println("bdi-stage1: Starting bdsh")
	// c := exec.Command("/bin/bdsh")
	// c.Stdin = tty
	// c.Stdout = tty
	// c.Stderr = tty
	// c.SysProcAttr = &syscall.SysProcAttr{
	// 	Setsid: true,
	// 	Setctty: true,
	// 	Ctty: 0,
	// }
	// if err := c.Run(); err!=nil {
	// 	fmt.Println(err)
	// }
}

