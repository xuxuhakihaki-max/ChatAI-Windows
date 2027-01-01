// Windows 11 x64. Read the browser's tab strip via the Windows accessibility
// API. Never walk into a web document, collect URLs or enable remote debugging.
package main

import (
	"context"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// UIAutomationClient.h: CUIAutomation8, IUIAutomation2,
// IUIAutomationSelectionItemPattern. All calls stay on an MTA thread.
var (
	clsAutomation = syscall.GUID{Data1: 0xe22ad333, Data2: 0xb25f, Data3: 0x460c, Data4: [8]byte{0x83, 0xd0, 0x05, 0x81, 0x10, 0x73, 0x95, 0xc9}}
	iidAutomation = syscall.GUID{Data1: 0x34723aff, Data2: 0x0c9d, Data3: 0x49d0, Data4: [8]byte{0x98, 0x96, 0x7a, 0xb5, 0x2d, 0xf8, 0xcd, 0x8a}}
	iidSelection  = syscall.GUID{Data1: 0xa8efa66a, Data2: 0x0fda, Data3: 0x421a, Data4: [8]byte{0x91, 0x94, 0x38, 0x02, 0x1f, 0x35, 0x78, 0xea}}
	oleAutomation = syscall.NewLazyDLL("oleaut32.dll")
	arrayDestroy  = oleAutomation.NewProc("SafeArrayDestroy")
	arrayLow      = oleAutomation.NewProc("SafeArrayGetLBound")
	arrayHigh     = oleAutomation.NewProc("SafeArrayGetUBound")
	arrayRead     = oleAutomation.NewProc("SafeArrayAccessData")
	arrayRelease  = oleAutomation.NewProc("SafeArrayUnaccessData")
	bstrLen       = oleAutomation.NewProc("SysStringLen")
	bstrFree      = oleAutomation.NewProc("SysFreeString")
)

type uiaObject struct{ vtable *[3]uintptr }

// COM vtable slots include IUnknown. Method signatures below are specific
// to each interface returned by the Windows SDK, never provided by a page.
//
//go:uintptrescapes
func (o *uiaObject) call(slot int, args ...uintptr) bool {
	if o == nil {
		return false
	}
	method := *(*uintptr)(unsafe.Add(unsafe.Pointer(o.vtable), uintptr(slot)*unsafe.Sizeof(uintptr(0))))
	params := append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)
	hr, _, _ := syscall.SyscallN(method, params...)
	runtime.KeepAlive(o)
	return int32(hr) >= 0
}
func (o *uiaObject) release() {
	if o != nil {
		o.call(2)
	}
}
func (el *uiaObject) runtimeID() string {
	var array uintptr
	if !el.call(4, uintptr(unsafe.Pointer(&array))) || array == 0 {
		return ""
	}
	defer arrayDestroy.Call(array)
	var lo, hi int32
	a, _, _ := arrayLow.Call(array, 1, uintptr(unsafe.Pointer(&lo)))
	b, _, _ := arrayHigh.Call(array, 1, uintptr(unsafe.Pointer(&hi)))
	length := int64(hi) - int64(lo) + 1
	if a != 0 || b != 0 || length <= 0 || length > 256 {
		return ""
	}
	var data *byte
	if r, _, _ := arrayRead.Call(array, uintptr(unsafe.Pointer(&data))); r != 0 || data == nil {
		return ""
	}
	defer arrayRelease.Call(array)
	// A UIA runtime ID is an opaque sequence of 32-bit signed integers.
	return string(unsafe.Slice(data, int(length*4)))
}
func (el *uiaObject) caption() string {
	var text *uint16
	if !el.call(23, uintptr(unsafe.Pointer(&text))) || text == nil {
		return ""
	}
	defer bstrFree.Call(uintptr(unsafe.Pointer(text)))
	n, _, _ := bstrLen.Call(uintptr(unsafe.Pointer(text)))
	return syscall.UTF16ToString(unsafe.Slice(text, int(min(n, 4096))))
}
func (el *uiaObject) item() *uiaObject {
	var result *uiaObject
	if !el.call(14, 10010, uintptr(unsafe.Pointer(&iidSelection)), uintptr(unsafe.Pointer(&result))) {
		return nil
	}
	return result
}

// CreatePropertyCondition(UIA_ControlTypePropertyId, VT_I4). On x64 the
// 24-byte VARIANT is passed by reference.
func (a *uiaObject) typeCondition(kind uint32) *uiaObject {
	v := [3]uint64{3, uint64(kind), 0}
	var c *uiaObject
	if !a.call(23, 30003, uintptr(unsafe.Pointer(&v)), uintptr(unsafe.Pointer(&c))) {
		return nil
	}
	return c
}
func (a *uiaObject) tabWalker() *uiaObject {
	tab := a.typeCondition(50019)
	defer tab.release()
	document := a.typeCondition(50030)
	defer document.release()
	var filter, walker *uiaObject
	if tab == nil || document == nil || !a.call(28, uintptr(unsafe.Pointer(tab)), uintptr(unsafe.Pointer(document)), uintptr(unsafe.Pointer(&filter))) || filter == nil {
		return nil
	}
	defer filter.release()
	if !a.call(13, uintptr(unsafe.Pointer(filter)), uintptr(unsafe.Pointer(&walker))) {
		return nil
	}
	return walker
}
func (walker *uiaObject) walk(slot int, from *uiaObject) (*uiaObject, bool) {
	var out *uiaObject
	ok := walker.call(slot, uintptr(unsafe.Pointer(from)), uintptr(unsafe.Pointer(&out)))
	return out, ok
}
func readTab(ctx context.Context, el *uiaObject, w desktopWindow, selectID string) (browserTab, bool) {
	t := browserTab{id: el.runtimeID(), title: el.caption()}
	item := el.item()
	if item == nil || t.id == "" {
		item.release()
		return t, false
	}
	defer item.release()
	if selectID != "" && selectID == t.id {
		if protectedPage(t.title) || ctx.Err() != nil || active() != w.handle || !sameBrowser(inspectWindow(w.handle), w) || !item.call(3) {
			return t, false
		}
	}
	var selected int32
	if !item.call(6, uintptr(unsafe.Pointer(&selected))) {
		return t, false
	}
	t.selected = selected != 0
	return t, true
}

// Documents are peers in the filtered view, never ancestors we descend into.
// This prevents page-provided ARIA tabs being mistaken for browser controls.
func inspectBrowserUI(ctx context.Context, w desktopWindow, selectID string, focus bool) []browserTab {
	if ctx.Err() != nil || !w.browser() {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 1900*time.Millisecond)
	defer cancel()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := ole32.NewProc("CoInitializeEx").Call(0, 0)
	if int32(hr) < 0 {
		return nil
	}
	defer ole32.NewProc("CoUninitialize").Call()
	var a *uiaObject
	hr, _, _ = ole32.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&clsAutomation)), 0, 1, uintptr(unsafe.Pointer(&iidAutomation)), uintptr(unsafe.Pointer(&a)))
	if int32(hr) < 0 || a == nil {
		return nil
	}
	defer a.release()
	a.call(61, 700) // IUIAutomation2::put_ConnectionTimeout
	a.call(63, 800) // put_TransactionTimeout
	var root *uiaObject
	if !a.call(6, w.handle, uintptr(unsafe.Pointer(&root))) || root == nil {
		return nil
	}
	defer root.release()
	if focus {
		if ctx.Err() == nil && sameBrowser(inspectWindow(w.handle), w) && active() != w.handle {
			root.call(3) // IUIAutomationElement::SetFocus on the browser window
		}
		return nil
	}
	walker := a.tabWalker()
	if walker == nil {
		return nil
	}
	defer walker.release()
	node, ok := walker.walk(4, root) // GetFirstChildElement
	var tabs []browserTab
	for count := 0; node != nil; count++ {
		if !ok || ctx.Err() != nil || count >= 256 {
			node.release()
			return nil
		}
		var kind int32
		if !node.call(21, uintptr(unsafe.Pointer(&kind))) {
			node.release()
			return nil
		}
		if kind == 50019 {
			t, valid := readTab(ctx, node, w, selectID)
			if !valid {
				node.release()
				return nil
			}
			tabs = append(tabs, t)
		}
		next, continued := walker.walk(6, node) // GetNextSiblingElement
		node.release()
		node, ok = next, continued
	}
	if !ok || ctx.Err() != nil {
		return nil
	}
	return tabs
}
func desktopTabs(ctx context.Context, w desktopWindow, selectID string) []browserTab {
	if selectID != "" {
		// Re-read the selection after switching: a one-pass enumeration may still
		// have observed the previously selected tab before Select() took effect.
		if inspectBrowserUI(ctx, w, selectID, false) == nil {
			return nil
		}
		if !waitDesktop(ctx, 90*time.Millisecond) || active() != w.handle {
			return nil
		}
	}
	return inspectBrowserUI(ctx, w, "", false)
}

// UI Automation is a second, standard focus request. Neither a successful
// COM call nor SetForegroundWindow's return value is proof of foreground.
func activateBrowser(ctx context.Context, w desktopWindow) bool {
	if bringForward(ctx, w) {
		return true
	}
	if ctx.Err() != nil || !sameBrowser(inspectWindow(w.handle), w) {
		return false
	}
	inspectBrowserUI(ctx, w, "", true)
	if !waitDesktop(ctx, 80*time.Millisecond) {
		return false
	}
	minimized, _, _ := iconic.Call(w.handle)
	return minimized == 0 && active() == w.handle && sameBrowser(inspectWindow(w.handle), w)
}
