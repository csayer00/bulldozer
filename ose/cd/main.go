// cd for bulldozer
// for this to be something to work on bdsh needs a directory shower implementation

package main

import "fmt"

func main() {
	fmt.Println("a")
}

// import (
// 	"fmt"
// 	"os"
// 	"syscall"
// )

// func Pid() {
// 	pid, _, _ := syscall.Syscall(syscall.SYS_GETPID, 0, 0, 0)
//     fmt.Println("cd is process:", pid)
// }

// func main() {
// 	Pid()
// 	err := os.Chdir(os.Args[1])
// 	if err != nil {
// 		fmt.Println(err)
// 	}
// }