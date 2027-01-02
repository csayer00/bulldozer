package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
)

func main() {
	fmt.Println("bulldozer init stage 2 (bdi-stage2) has been started")
	fmt.Println("bdi-stage2: Starting tty0")
	time.Sleep(1 * time.Second)
	tty, err := os.OpenFile("/dev/tty1", os.O_RDWR, 0)
	if err != nil {
		fmt.Println("bdi-stage2+warn: Failed to open tty1. Using /dev/console and continuing")
	}
	if f, err := os.OpenFile("/dev/tty1", os.O_RDWR, 0); err != nil {
    	fmt.Println("bdi-stage2+err: tty not active or not running.", err)
	} else {
    	f.Close()
    	fmt.Println("bdi-stage2: tty comfirmed running")
	}
	fmt.Println("bdi-stage2: Starting bdsh")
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