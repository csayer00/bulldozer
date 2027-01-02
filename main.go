package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
)
func Pid() {
	pid, _, _ := syscall.Syscall(syscall.SYS_GETPID, 0, 0, 0)
    fmt.Println("Proccess: ", pid)
}
func main() {
	fmt.Println("bulldozer init (bdi) has been started")
	fmt.Println("bdi: Now mounting /proc")
	if err := syscall.Mount("proc", "/proc", "proc", 0, ""); err != nil {
	    fmt.Println("bdi+err: Mounting /proc failed:", err)
	}
	fmt.Println("bdi: Mounted /proc")
	fmt.Println("bdi: Now mounting /sys")
	if err := syscall.Mount("sysfs", "/sys", "sysfs", 0, ""); err != nil {
	    fmt.Println("bdi+err: Mounting /sys failed:", err)
	}
	fmt.Println("bdi: Mounted /sys")
	fmt.Println("bdi: Now mounting /dev")
	if err := syscall.Mount("devtmpfs", "/dev", "devtmpfs", 0, ""); err != nil {
	    fmt.Println("bdi+err: Mounting /dev failed:", err)
	}
	fmt.Println("bdi: Mounted /dev")
	fmt.Println("bdi: Starting tty0")
	time.Sleep(1 * time.Second)
	tty, err := os.OpenFile("/dev/tty1", os.O_RDWR, 0)
	if err != nil {
		fmt.Println("bdi+warn: Failed to open tty1. Using /dev/console and continuing")
	}
	if f, err := os.OpenFile("/dev/tty1", os.O_RDWR, 0); err != nil {
    	fmt.Println("bdi+err: tty not active or not running.", err)
	} else {
    	f.Close()
    	fmt.Println("bdi: tty comfirmed running")
	}
	fmt.Println("bdi: Starting bdsh")
	c := exec.Command("/bin/bdsh")
	c.Stdin = tty
	c.Stdout = tty
	c.Stderr = tty
	c.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true,
		Setctty: true,
		Ctty: 0,
	}
	if err := c.Run(); err!=nil {
		fmt.Println(err)
	}
}

