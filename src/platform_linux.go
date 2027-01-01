package main

import (
	"fmt"
	"os/exec"
	"syscall"
)

func freeSpace(p string) int64 {
	var v syscall.Statfs_t
	syscall.Statfs(p, &v)
	return int64(v.Bavail) * v.Bsize
}
func prepareOS()                     {}
func options(cmd *exec.Cmd)          { cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL} }
func alert(s string)                 { fmt.Println(s) }
func openPage(url string)            { fmt.Println(url) }
func supervise(cmd *exec.Cmd) func() { return func() {} }
