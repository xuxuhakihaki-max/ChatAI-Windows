package main

import (
	"context"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var user32 = syscall.NewLazyDLL("user32.dll")
var (
	enumWindows      = user32.NewProc("EnumWindows")
	visible          = user32.NewProc("IsWindowVisible")
	getWindow        = user32.NewProc("GetWindow")
	windowText       = user32.NewProc("GetWindowTextW")
	windowClass      = user32.NewProc("GetClassNameW")
	windowPID        = user32.NewProc("GetWindowThreadProcessId")
	currentWindow    = user32.NewProc("GetForegroundWindow")
	iconic           = user32.NewProc("IsIconic")
	restoreWindow    = user32.NewProc("ShowWindowAsync")
	foregroundWindow = user32.NewProc("SetForegroundWindow")
	toTop            = user32.NewProc("BringWindowToTop")
	imagePath        = kernel.NewProc("QueryFullProcessImageNameW")
	sendKeys         = user32.NewProc("SendInput")
	keyState         = user32.NewProc("GetAsyncKeyState")
	postClose        = user32.NewProc("PostMessageW")
)

func inspectWindow(h uintptr) desktopWindow {
	if h == 0 {
		return desktopWindow{}
	}
	if ok, _, _ := visible.Call(h); ok == 0 {
		return desktopWindow{}
	}
	if owner, _, _ := getWindow.Call(h, 4); owner != 0 {
		return desktopWindow{}
	}
	var pid uint32
	windowPID.Call(h, uintptr(unsafe.Pointer(&pid)))
	if pid <= 4 {
		return desktopWindow{}
	}
	var title [1024]uint16
	var class [256]uint16
	n, _, _ := windowText.Call(h, uintptr(unsafe.Pointer(&title[0])), uintptr(len(title)))
	if n == 0 {
		return desktopWindow{}
	}
	windowClass.Call(h, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)))
	p, err := syscall.OpenProcess(0x1000, false, pid)
	if err != nil {
		return desktopWindow{}
	}
	defer syscall.CloseHandle(p)
	var buf [32768]uint16
	length := uint32(len(buf))
	ok, _, _ := imagePath.Call(uintptr(p), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&length)))
	if ok == 0 {
		return desktopWindow{}
	}
	return desktopWindow{h, pid, syscall.UTF16ToString(buf[:length]), syscall.UTF16ToString(title[:]), syscall.UTF16ToString(class[:])}
}

// Use one callback for the lifetime of the app. EnumWindows calls it
// synchronously in Z order. Avoid casting any untrusted LPARAM to a pointer.
var enumeration struct {
	sync.Mutex
	rows []desktopWindow
}
var collectWindows = syscall.NewCallback(func(h, extra uintptr) uintptr {
	if w := inspectWindow(h); w.handle != 0 {
		enumeration.rows = append(enumeration.rows, w)
	}
	return 1
})

func windowsNow() []desktopWindow {
	enumeration.Lock()
	defer enumeration.Unlock()
	enumeration.rows = nil
	enumWindows.Call(collectWindows, 0)
	return enumeration.rows
}
func active() uintptr { h, _, _ := currentWindow.Call(); return h }
func bringForward(ctx context.Context, w desktopWindow) bool {
	for i := 0; i < 3 && ctx.Err() == nil; i++ {
		if !sameWindow(inspectWindow(w.handle), w) {
			return false
		}
		if minimized, _, _ := iconic.Call(w.handle); minimized != 0 {
			restoreWindow.Call(w.handle, 9)
		} else if i == 1 && active() != w.handle && w.browser() {
			restoreWindow.Call(w.handle, 5) // SW_SHOW, preserve current size
		}
		if active() != w.handle {
			toTop.Call(w.handle)
			foregroundWindow.Call(w.handle)
		}
		if !waitDesktop(ctx, 65*time.Millisecond) {
			return false
		}
		if minimized, _, _ := iconic.Call(w.handle); minimized == 0 && active() == w.handle && sameWindow(inspectWindow(w.handle), w) {
			return true
		}
	}
	return false
}

// Prefer a newly-created window, then an activated existing instance.
// Never use permanent topmost, injected Alt presses or foreground lock overrides.
func focusAfter(ctx context.Context, before []desktopWindow, path, name string, browser bool) bool {
	known := map[uintptr]bool{}
	for _, w := range before {
		known[w.handle] = true
	}
	for i := 0; i < 20 && waitDesktop(ctx, 100*time.Millisecond); i++ {
		var best desktopWindow
		for _, w := range windowsNow() {
			if w.chatTab() {
				continue
			}
			if browser && !w.browser() {
				continue
			}
			if path != "" && !strings.EqualFold(path, w.path) || path == "" && name != "" && windowKey(w.path) != keyName(name) {
				continue
			}
			if !known[w.handle] || active() == w.handle {
				return bringForward(ctx, w)
			}
			if best.handle == 0 {
				best = w
			}
		}
		if i >= 4 && best.handle != 0 && (path != "" || name != "") {
			return bringForward(ctx, best)
		}
	}
	return false
}

// INPUT is 40 bytes on Windows x64. KEYBDINPUT begins at offset 8.
// Send the four keys as a single ordered batch only after identity checks.
type keyboardInput struct {
	Kind, Pad          uint32
	Key, Scan          uint16
	Flags, Time, Align uint32
	Extra, Unused      uintptr
}

func closeTab(ctx context.Context, w desktopWindow) bool {
	if !viable(w) || active() != w.handle {
		return false
	}
	for _, vk := range []uintptr{0x10, 0x11, 0x12, 0x5b, 0x5c, 0x57} {
		down, _, _ := keyState.Call(vk)
		if down&0x8000 != 0 {
			return false
		}
	}
	batch := [4]keyboardInput{{Kind: 1, Key: 0x11}, {Kind: 1, Key: 0x57}, {Kind: 1, Key: 0x57, Flags: 2}, {Kind: 1, Key: 0x11, Flags: 2}}
	now := inspectWindow(w.handle)
	if ctx.Err() != nil || !sameWindow(now, w) || !now.browser() || now.chatTab() || now.title != w.title || active() != w.handle {
		return false
	}
	n, _, _ := sendKeys.Call(4, uintptr(unsafe.Pointer(&batch[0])), unsafe.Sizeof(batch[0]))
	return n == 4
}
func closeDesktop(ctx context.Context, q quickIntent, app appLink) string {
	name := q.query
	if app.process != "" {
		name = app.process
	}
	w, ok := targetWindow(windowsNow(), name, app.path, false)
	if !ok {
		return "Không tìm thấy cửa sổ phù hợp để đóng."
	}
	now := inspectWindow(w.handle)
	if !sameWindow(now, w) || !now.safeApp() || now.chatTab() || ctx.Err() != nil {
		return "Cửa sổ đã thay đổi. Chưa đóng ứng dụng."
	}
	sent, _, _ := postClose.Call(w.handle, 0x10, 0, 0) // WM_CLOSE, application may prompt to save
	if sent == 0 {
		return "Windows chưa cho phép đóng cửa sổ này."
	}
	return "Đã gửi yêu cầu đóng " + q.query + "."
}

func requestBrowserClose(ctx context.Context, w desktopWindow) bool {
	now := inspectWindow(w.handle)
	if ctx.Err() != nil || !sameBrowser(now, w) || !viable(now) || now.title != w.title {
		return false
	}
	sent, _, _ := postClose.Call(now.handle, 0x10, 0, 0) // WM_CLOSE, not TerminateProcess
	return sent != 0
}
func browserDesktop() browserOps {
	return browserOps{list: windowsNow, active: active, inspect: inspectWindow, activate: activateBrowser, tabs: desktopTabs, shortcut: closeTab, closeWindow: requestBrowserClose}
}
