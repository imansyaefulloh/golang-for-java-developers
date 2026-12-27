package main

import (
	"fmt"
	"os/exec"
	"syscall"
)

// It ends, but leaves a process behind that holds its output open.
func main() {
	left := exec.Command("sleep", "60")
	left.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	fmt.Println("left something behind:", left.Start() == nil)
}
