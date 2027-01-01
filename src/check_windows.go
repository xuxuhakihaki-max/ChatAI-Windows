package main

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

// Do not resolve an executable from the working directory or the user's PATH.
func smiPath() string {
	var buf [32768]uint16
	n, _, _ := kernel.NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 || n >= uintptr(len(buf)) {
		return ""
	}
	dir := syscall.UTF16ToString(buf[:n])
	legacy := filepath.Join(os.Getenv("ProgramFiles"), "NVIDIA Corporation", "NVSMI", "nvidia-smi.exe")
	for _, path := range []string{filepath.Join(dir, "nvidia-smi.exe"), legacy} {
		if filepath.IsAbs(path) && size(path) > 0 {
			return path
		}
	}
	return ""
}
