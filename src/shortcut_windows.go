package main

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

// Read the Start Menu's existing link on a COM apartment. Loading and reading
// it does not run it. Do not invoke Resolve (which can search a network).
type shellInterface struct{ table *[21]uintptr }

func (i *shellInterface) release() { syscall.SyscallN(i.table[2], uintptr(unsafe.Pointer(i))) }
func shellID(n uint32) syscall.GUID {
	return syscall.GUID{Data1: n, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
}

var ole32 = syscall.NewLazyDLL("ole32.dll")

func readShortcut(file string) (string, string) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := ole32.NewProc("CoInitializeEx").Call(0, 2)
	if int32(hr) < 0 {
		return "", ""
	}
	defer ole32.NewProc("CoUninitialize").Call()
	cls, shell, persist := shellID(0x21401), shellID(0x214f9), shellID(0x10b)
	var link, loader *shellInterface
	hr, _, _ = ole32.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&cls)), 0, 1, uintptr(unsafe.Pointer(&shell)), uintptr(unsafe.Pointer(&link)))
	if int32(hr) < 0 || link == nil {
		return "", ""
	}
	defer link.release()
	hr, _, _ = syscall.SyscallN(link.table[0], uintptr(unsafe.Pointer(link)), uintptr(unsafe.Pointer(&persist)), uintptr(unsafe.Pointer(&loader)))
	if int32(hr) < 0 || loader == nil {
		return "", ""
	}
	defer loader.release()
	p, e := syscall.UTF16PtrFromString(file)
	if e != nil {
		return "", ""
	}
	hr, _, _ = syscall.SyscallN(loader.table[5], uintptr(unsafe.Pointer(loader)), uintptr(unsafe.Pointer(p)), 0)
	if int32(hr) < 0 {
		return "", ""
	}
	var path, args [32768]uint16
	hr, _, _ = syscall.SyscallN(link.table[3], uintptr(unsafe.Pointer(link)), uintptr(unsafe.Pointer(&path[0])), uintptr(len(path)), 0, 0)
	if hr != 0 {
		return "", ""
	}
	hr, _, _ = syscall.SyscallN(link.table[10], uintptr(unsafe.Pointer(link)), uintptr(unsafe.Pointer(&args[0])), uintptr(len(args)))
	if int32(hr) < 0 {
		return "", ""
	}
	return syscall.UTF16ToString(path[:]), syscall.UTF16ToString(args[:])
}

type appLink struct{ file, path, process string }

var squirrel = regexp.MustCompile("(?i)^--processStart[ =]\"?([a-z0-9_. -]+)[.]exe\"?$")

func resolveApp(short shortcut) appLink {
	if short.path == "" || !filepath.IsAbs(short.path) || !strings.EqualFold(filepath.Ext(short.path), ".lnk") {
		return appLink{}
	}
	p, args := readShortcut(short.path)
	if !filepath.IsAbs(p) || strings.HasPrefix(p, "\\\\") || !strings.EqualFold(filepath.Ext(p), ".exe") {
		return appLink{}
	}
	v, err := os.Stat(p)
	if err != nil || !v.Mode().IsRegular() {
		return appLink{}
	}
	// A common Discord/Teams installation points at the Squirrel launcher.
	if imageName(p) == "update" {
		if m := squirrel.FindStringSubmatch(strings.TrimSpace(args)); m != nil && keyName(m[1]) == keyName(short.name) && !blockedProgram(m[1]) {
			return appLink{short.path, "", keyName(m[1])}
		}
		return appLink{}
	}
	if blockedProgram(imageName(p)) || strings.ContainsAny(args, "\r\n") {
		return appLink{}
	}
	for _, token := range []string{"--uninstall", "/uninstall", "/remove", "--remove", "--delete", "--shutdown", "--remote-debugging", "--load-extension", "--disable-web-security", "--no-sandbox", "javascript:", "file://", "data:"} {
		if strings.Contains(strings.ToLower(args), token) {
			return appLink{}
		}
	}
	if imageName(p) == "chrome_proxy" || imageName(p) == "msedge_proxy" {
		if strings.Contains(args, "--app-id=") {
			return appLink{short.path, "", strings.TrimSuffix(imageName(p), "_proxy")}
		}
		return appLink{}
	}
	if !regularAppPath(p) {
		return appLink{}
	}
	return appLink{short.path, p, windowKey(p)}
}
