package main

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var errInput = errors.New("Không gửi được đầy đủ phím hoặc chuột. Hãy kiểm tra tiêu điểm và quyền cửa sổ.")

func inputReady(ctx context.Context, s screen) bool {
	if ctx.Err() != nil || active() != s.win.handle {
		return false
	}
	w := inspectWindow(active())
	if !sameWindow(w, s.win) || w.title != s.win.title || w.chatTab() || w.class != s.win.class || !w.safeApp() {
		return false
	}
	for _, vk := range []uintptr{0x10, 0x11, 0x12, 0x5b, 0x5c, 0x1b, 1, 2} {
		down, _, _ := keyState.Call(vk)
		if down&0x8000 != 0 {
			return false
		}
	}
	return ctx.Err() == nil
}
func sendKeyboard(ctx context.Context, s screen, b []keyboardInput) error {
	if len(b) == 0 || !inputReady(ctx, s) {
		return errFocus
	}
	n, _, last := sendKeys.Call(uintptr(len(b)), uintptr(unsafe.Pointer(&b[0])), unsafe.Sizeof(b[0]))
	if n != uintptr(len(b)) {
		return desktopFailure(fmt.Sprintf("SendInput (%d/%d, kiểm tra mức quyền cửa sổ đích)", n, len(b)), last)
	}
	return nil
}
func sendChord(ctx context.Context, s screen, keys []uint16) error {
	var batch []keyboardInput
	for _, k := range keys {
		batch = append(batch, keyboardInput{Kind: 1, Key: k})
	}
	for i := len(keys) - 1; i >= 0; i-- {
		batch = append(batch, keyboardInput{Kind: 1, Key: keys[i], Flags: 2})
	}
	return sendKeyboard(ctx, s, batch)
}

func clipSequence() uintptr { v, _, _ := user32.NewProc("GetClipboardSequenceNumber").Call(); return v }
func globalText(v []uint16) uintptr {
	if len(v) == 0 {
		return 0
	}
	n := uintptr(len(v) * 2)
	h, _, _ := kernel.NewProc("GlobalAlloc").Call(2, n)
	if h == 0 {
		return 0
	}
	addr, _, _ := kernel.NewProc("GlobalLock").Call(h)
	if addr == 0 {
		kernel.NewProc("GlobalFree").Call(h)
		return 0
	}
	kernel.NewProc("RtlMoveMemory").Call(addr, uintptr(unsafe.Pointer(&v[0])), n)
	kernel.NewProc("GlobalUnlock").Call(h)
	return h
}
func savedText() (uintptr, bool) {
	// Only borrow the clipboard when empty or plain text. Never discard
	// pictures, file lists, rich text or application-specific formats.
	var format uintptr
	for {
		format, _, _ = user32.NewProc("EnumClipboardFormats").Call(format)
		if format == 0 {
			break
		}
		if format != 1 && format != 7 && format != 13 && format != 16 {
			return 0, false
		}
	}
	count, _, _ := user32.NewProc("CountClipboardFormats").Call()
	if count == 0 {
		return 0, true
	}
	handle, _, _ := user32.NewProc("GetClipboardData").Call(13)
	if handle == 0 {
		return 0, false
	}
	size, _, _ := kernel.NewProc("GlobalSize").Call(handle)
	if size < 2 || size%2 != 0 || size > 2<<20 {
		return 0, false
	}
	p, _, _ := kernel.NewProc("GlobalLock").Call(handle)
	if p == 0 {
		return 0, false
	}
	old := make([]uint16, size/2)
	kernel.NewProc("RtlMoveMemory").Call(uintptr(unsafe.Pointer(&old[0])), p, size)
	kernel.NewProc("GlobalUnlock").Call(handle)
	copyHandle := globalText(old)
	clear(old)
	return copyHandle, copyHandle != 0
}
func putText(h *uintptr) bool {
	if *h == 0 {
		return true
	}
	done, _, _ := user32.NewProc("SetClipboardData").Call(13, *h)
	if done == 0 {
		return false
	}
	*h = 0 // owned by Windows
	return true
}
func borrowClipboard(ctx context.Context, s screen, text []uint16) (bool, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	class, _ := syscall.UTF16PtrFromString("STATIC")
	hwnd, _, _ := user32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(class)), 0, 0, 0, 0, 0, 0, ^uintptr(2), 0, 0, 0)
	if hwnd == 0 {
		return false, nil
	}
	defer user32.NewProc("DestroyWindow").Call(hwnd)
	open, closeCB, empty := user32.NewProc("OpenClipboard"), user32.NewProc("CloseClipboard"), user32.NewProc("EmptyClipboard")
	if ok, _, _ := open.Call(hwnd); ok == 0 {
		return false, nil
	}
	old, ok := savedText()
	if !ok {
		closeCB.Call()
		return false, nil
	}
	next := globalText(text)
	defer func() {
		for _, p := range []uintptr{old, next} {
			if p != 0 {
				kernel.NewProc("GlobalFree").Call(p)
			}
		}
	}()
	if next == 0 || !inputReady(ctx, s) {
		closeCB.Call()
		return false, nil
	}
	if ok, _, _ := empty.Call(); ok == 0 {
		closeCB.Call()
		return false, nil
	}
	if !putText(&next) {
		putText(&old)
		closeCB.Call()
		return true, errInput
	}
	seq := clipSequence()
	closeCB.Call()
	var err error
	if seq == 0 || seq != clipSequence() {
		err = errors.New("Clipboard đã thay đổi.")
	} else {
		err = sendChord(ctx, s, []uint16{17, 86})
		if err == nil {
			waitDesktop(ctx, 260*time.Millisecond)
		}
	}
	// Cleanup is independent of cancellation, but may never overwrite a
	// newer clipboard owned by another application.
	for i := 0; i < 8; i++ {
		if seq != clipSequence() {
			return true, err
		}
		if yes, _, _ := open.Call(hwnd); yes != 0 {
			defer closeCB.Call()
			if seq != clipSequence() {
				return true, err
			}
			if yes, _, _ := empty.Call(); yes == 0 || !putText(&old) {
				return true, errors.New("Chưa khôi phục được Clipboard.")
			}
			return true, err
		}
		time.Sleep(18 * time.Millisecond)
	}
	return true, errors.New("Clipboard đang bận. Chưa xác nhận khôi phục.")
}
func typeAgent(ctx context.Context, s screen, text string) error {
	u, err := syscall.UTF16FromString(text)
	if err != nil {
		return errInput
	}
	if needsClipboard(text) {
		if attempted, err := borrowClipboard(ctx, s, u); attempted {
			return err
		}
	}
	batch := make([]keyboardInput, 0, len(u)*2)
	for _, v := range u[:len(u)-1] {
		if v == 10 || v == 13 {
			return errors.New("Không dán được văn bản nhiều dòng một cách an toàn.")
		}
		batch = append(batch, keyboardInput{Kind: 1, Scan: v, Flags: 4}, keyboardInput{Kind: 1, Scan: v, Flags: 6})
	}
	return sendKeyboard(ctx, s, batch)
}

type agentMouse struct {
	Kind, Pad                uint32
	X, Y                     int32
	Data, Flags, Time, Align uint32
	Extra                    uintptr
}

func mouseAgent(ctx context.Context, s screen, a agentAction) error {
	defer physicalPixels()()
	x, y := s.Left+s.Width/2, s.Top+s.Height/2
	if a.Action != "scroll" {
		x = s.Left + (*a.X*2+1)*s.Width/(2*s.W)
		y = s.Top + (*a.Y*2+1)*s.Height/(2*s.H)
	}
	if !inputReady(ctx, s) {
		return errFocus
	}
	if ok, _, last := user32.NewProc("SetCursorPos").Call(uintptr(x), uintptr(y)); ok == 0 {
		return desktopFailure("SetCursorPos", last)
	}
	var pt [2]int32
	if ok, _, last := user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&pt))); ok == 0 {
		return desktopFailure("GetCursorPos", last)
	}
	if int(pt[0]) != x || int(pt[1]) != y {
		return errInput
	}
	h, _, _ := user32.NewProc("WindowFromPoint").Call(uintptr(uint32(x)) | uintptr(uint32(y))<<32)
	root, _, _ := user32.NewProc("GetAncestor").Call(h, 2)
	if root != s.win.handle || !inputReady(ctx, s) {
		return errFocus
	}
	if a.Action == "move" {
		return nil
	}
	b := []agentMouse{{Flags: 2}, {Flags: 4}}
	if a.Action == "scroll" {
		delta := int32(360)
		if a.Target == "down" {
			delta = -delta
		}
		b = []agentMouse{{Flags: 0x800, Data: uint32(delta)}}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	n, _, last := sendKeys.Call(uintptr(len(b)), uintptr(unsafe.Pointer(&b[0])), unsafe.Sizeof(b[0]))
	if int(n) != len(b) {
		return desktopFailure(fmt.Sprintf("SendInput (%d/%d, kiểm tra mức quyền cửa sổ đích)", n, len(b)), last)
	}
	return nil
}
func agentInput(ctx context.Context, a agentAction, s screen) (string, error) {
	if err := restoreTarget(ctx, s); err != nil {
		return "", err
	}
	fresh, err := (nativeDesktop{}).Inspect(ctx)
	if err != nil {
		return "", err
	}
	if fresh.accessErr != nil {
		return "", fresh.accessErr
	}
	if fresh.Password || fresh.focusID != s.focusID || changed(s, fresh) {
		return "", errFocus
	}
	switch a.Action {
	case "hotkey":
		err = sendChord(ctx, s, agentKeys[a.Target])
	case "type":
		err = typeAgent(ctx, s, a.Text)
	case "move", "scroll", "click":
		err = mouseAgent(ctx, s, a)
	default:
		return "", errInput
	}
	if err != nil {
		return "", err
	}
	return "Đã gửi thao tác " + a.Action + ".", nil
}
