package main

import (
	"fmt"
	"log"
	"golang.org/x/sys/unix"
)

func bts(b []byte) string {
	for i, v := range b {
		if v == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}

func main() {
	var uts unix.Utsname
	if err := unix.Uname(&uts); err != nil {
		log.Fatal(err)
	}

	sysname := bts(uts.Sysname[:]) // Kernel name
	nodename := bts(uts.Nodename[:]) // Hostname
	release := bts(uts.Release[:]) // Kernel release
	version := bts(uts.Version[:]) // Kernel version
	machine := bts(uts.Machine[:])
	fmt.Printf("%s %s %s %s %s GNU/Linux bulldozer\n", sysname, nodename, release, version, machine)
}
