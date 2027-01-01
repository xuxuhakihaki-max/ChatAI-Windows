package main

import (
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

// Per-user Windows DPAPI, outside the portable application and its backups.
// A failed read or write never falls back to a plaintext private key.
func protectLAN(raw []byte, encrypt bool) []byte {
	if len(raw) == 0 || len(raw) > 64*1024 {
		return nil
	}
	type blob struct {
		Size uint32
		Data *byte
	}
	input := blob{uint32(len(raw)), &raw[0]}
	var output blob
	name := "CryptProtectData"
	if !encrypt {
		name = "CryptUnprotectData"
	}
	dll := syscall.NewLazyDLL("Crypt32.dll")
	proc := dll.NewProc(name)
	if proc.Find() != nil {
		return nil
	}
	// CRYPTPROTECT_UI_FORBIDDEN, current user only
	ok, _, _ := proc.Call(uintptr(unsafe.Pointer(&input)), 0, 0, 0, 0, 1, uintptr(unsafe.Pointer(&output)))
	runtime.KeepAlive(raw)
	if ok == 0 || output.Data == nil {
		return nil
	}
	defer syscall.LocalFree(syscall.Handle(uintptr(unsafe.Pointer(output.Data))))
	if output.Size > 65536 {
		return nil
	}
	return append([]byte(nil), unsafe.Slice(output.Data, int(output.Size))...)
}
func lanKeyPath(ip string) string {
	dir, err := os.UserCacheDir()
	if err != nil || !filepath.IsAbs(dir) {
		return ""
	}
	return filepath.Join(dir, "ChatAI", "lan-tls", "ip-"+ip+".dpapi")
}
func loadLANKey(ip string) []byte {
	path := lanKeyPath(ip)
	if path == "" || size(path) > 65536 {
		return nil
	}
	p, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return protectLAN(p, false)
}
func storeLANKey(ip string, raw []byte) {
	path := lanKeyPath(ip)
	encrypted := protectLAN(raw, true)
	if path == "" || len(encrypted) == 0 {
		return
	}
	dir := filepath.Dir(path)
	if os.MkdirAll(dir, 0700) != nil {
		return
	}
	f, e := os.CreateTemp(dir, ".tls-*")
	if e != nil {
		return
	}
	defer os.Remove(f.Name())
	_, e = f.Write(encrypted)
	if f.Close() != nil || e != nil {
		return
	}
	_ = os.Rename(f.Name(), path)
}
