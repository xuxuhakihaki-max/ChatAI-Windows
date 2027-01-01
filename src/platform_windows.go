package main

import (
	"os/exec"
	"syscall"
	"unsafe"
)

var kernel = syscall.NewLazyDLL("kernel32.dll")

func freeSpace(p string) int64 {
	var n int64
	v, _ := syscall.UTF16PtrFromString(p)
	ok, _, _ := kernel.NewProc("GetDiskFreeSpaceExW").Call(uintptr(unsafe.Pointer(v)), uintptr(unsafe.Pointer(&n)), 0, 0)
	if ok == 0 {
		return 1 << 62
	}
	return n
}
func prepareOS() {
	kernel.NewProc("SetErrorMode").Call(3)
}

// Keep the job handle open for exactly the lifetime of the inference
// child. Closing it early would terminate a live process, never closing
// it leaks a kernel handle for each model change and diagnostic run.
func supervise(cmd *exec.Cmd) func() {
	noop := func() {}
	j, _, _ := kernel.NewProc("CreateJobObjectW").Call(0, 0)
	if j == 0 {
		return noop
	}
	release := func() { _ = syscall.CloseHandle(syscall.Handle(j)) }
	var info [144]byte
	*(*uint32)(unsafe.Pointer(&info[16])) = 0x2000
	ok, _, _ := kernel.NewProc("SetInformationJobObject").Call(j, 9, uintptr(unsafe.Pointer(&info[0])), uintptr(len(info)))
	if ok == 0 {
		release()
		return noop
	}
	h, err := syscall.OpenProcess(0x101, false, uint32(cmd.Process.Pid))
	if err != nil {
		release()
		return noop
	}
	assigned, _, _ := kernel.NewProc("AssignProcessToJobObject").Call(j, uintptr(h))
	_ = syscall.CloseHandle(h)
	if assigned == 0 {
		release()
		return noop
	}
	return release
}
func options(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
func alert(s string) {
	p, _ := syscall.UTF16PtrFromString(s)
	t, _ := syscall.UTF16PtrFromString("ChatAI")
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(t)), 0x40)
}
func openPage(url string) {
	u, _ := syscall.UTF16PtrFromString(url)
	n, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0, 0, uintptr(unsafe.Pointer(u)), 0, 0, 1)
	if n <= 32 {
		alert("Mở trình duyệt và truy cập " + url)
	}
}
