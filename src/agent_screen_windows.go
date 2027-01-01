package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"math"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type nativeDesktop struct{}

var gdi = syscall.NewLazyDLL("gdi32.dll")
var errFocus = errors.New("Cửa sổ, ô nhập hoặc vị trí đã đổi. Không gửi thao tác.")

func watchEscape(ctx context.Context, stop func()) {
	// Only inspect the pressed state of VK_ESCAPE while an operation is live.
	tick := time.NewTicker(12 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			key, _, _ := keyState.Call(0x1b)
			if key&0x8000 != 0 && ctx.Err() == nil {
				stop()
				return
			}
		}
	}
}
func agentFreeVRAM(parent context.Context) int {
	path := smiPath()
	if path == "" {
		return 0
	}
	ctx, cancel := context.WithTimeout(parent, 1400*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--query-gpu=memory.free", "--format=csv,noheader,nounits")
	options(cmd)
	b, err := cmd.Output()
	if err != nil {
		return 0
	}
	values := strings.Fields(string(b))
	if len(values) != 1 {
		return 0
	}
	n, _ := strconv.Atoi(values[0])
	return n
}

func physicalPixels() func() {
	runtime.LockOSThread()
	proc := user32.NewProc("SetThreadDpiAwarenessContext")
	old, _, _ := proc.Call(^uintptr(3)) // PER_MONITOR_AWARE_V2
	return func() {
		if old != 0 {
			proc.Call(old)
		}
		runtime.UnlockOSThread()
	}
}
func metric(index int) int {
	v, _, _ := user32.NewProc("GetSystemMetrics").Call(uintptr(index))
	return int(int32(v))
}
func frame(w desktopWindow) (screen, error) {
	var rect [4]int32
	if ok, _, last := user32.NewProc("GetWindowRect").Call(w.handle, uintptr(unsafe.Pointer(&rect))); ok == 0 {
		return screen{}, desktopFailure("GetWindowRect", last)
	}
	x0, y0 := metric(76), metric(77)
	x, y := max(x0, int(rect[0])), max(y0, int(rect[1]))
	width, height := min(x0+metric(78), int(rect[2]))-x, min(y0+metric(79), int(rect[3]))-y
	if width < 8 || height < 8 || width > 32768 || height > 32768 {
		return screen{}, errFocus
	}
	factor := math.Min(1, math.Min(960/float64(width), 600/float64(height)))
	return screen{win: w, Title: w.title, Left: x, Top: y, Width: width, Height: height, W: max(1, int(float64(width)*factor)), H: max(1, int(float64(height)*factor))}, nil
}

// Copy only the visible foreground window region, downsampling directly
// into a top-down 32-bit DIB. No full-resolution bitmap or disk file.
func capture(s *screen) error {
	dc, _, _ := user32.NewProc("GetDC").Call(0)
	if dc == 0 {
		return errFocus
	}
	defer user32.NewProc("ReleaseDC").Call(0, dc)
	mem, _, _ := gdi.NewProc("CreateCompatibleDC").Call(dc)
	if mem == 0 {
		return errFocus
	}
	defer gdi.NewProc("DeleteDC").Call(mem)
	info := [11]int32{40, int32(s.W), -int32(s.H), 1 | 32<<16}
	var bits *byte
	bmp, _, _ := gdi.NewProc("CreateDIBSection").Call(dc, uintptr(unsafe.Pointer(&info[0])), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		return errFocus
	}
	defer gdi.NewProc("DeleteObject").Call(bmp)
	prev, _, _ := gdi.NewProc("SelectObject").Call(mem, bmp)
	if prev == 0 {
		return errFocus
	}
	defer gdi.NewProc("SelectObject").Call(mem, prev)
	gdi.NewProc("SetStretchBltMode").Call(mem, 4)
	gdi.NewProc("SetBrushOrgEx").Call(mem, 0, 0, 0)
	done, _, last := gdi.NewProc("StretchBlt").Call(mem, 0, 0, uintptr(s.W), uintptr(s.H), dc, uintptr(s.Left), uintptr(s.Top), uintptr(s.Width), uintptr(s.Height), 0x00cc0020)
	if done == 0 {
		return desktopFailure("StretchBlt", last)
	}
	gdi.NewProc("GdiFlush").Call()
	pix := unsafe.Slice(bits, s.W*s.H*4)
	img := &image.RGBA{Pix: pix, Stride: 4 * s.W, Rect: image.Rect(0, 0, s.W, s.H)}
	for i := 0; i < len(pix); i += 4 {
		pix[i], pix[i+2], pix[i+3] = pix[i+2], pix[i], 255
	}
	var buf bytes.Buffer
	for _, quality := range []int{68, 46, 27} {
		buf.Reset()
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
			return err
		}
		if buf.Len() <= 256<<10 {
			s.JPEG = buf.Bytes()
			return nil
		}
	}
	return errors.New("Ảnh cửa sổ quá lớn.")
}

//go:embed agent_accessibility.ps1
var accessibilityScript string

func (nativeDesktop) Inspect(ctx context.Context) (screen, error) {
	if ctx.Err() != nil {
		return screen{}, ctx.Err()
	}
	defer physicalPixels()()
	w := inspectWindow(active())
	if w.handle == 0 {
		return screen{}, errFocus
	}
	s, err := frame(w)
	if err != nil {
		return screen{}, err
	}
	// Never present ChatAI's own controls, secrets or confirmations to a planner.
	if w.chatTab() || !w.safeApp() {
		s.Title = "Cửa sổ được bảo vệ"
		s.Tree = "Không thao tác tại đây"
		s.Password = true
		return s, nil
	}
	meta, e := safePowerShell(ctx, accessibilityScript, []string{fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d", w.handle, s.Left, s.Top, s.Width, s.Height, s.W, s.H)}, 3500*time.Millisecond)
	var a struct {
		Tree, Focus string
		Secret      *bool
		UID         string
	}
	if e == nil && json.Unmarshal(bytes.TrimPrefix(meta, []byte{239, 187, 191}), &a) == nil && a.Secret != nil && (*a.Secret || a.UID != "") {
		s.Tree = clipAgent(a.Tree, 2000)
		s.Focus = clipAgent(a.Focus, 120)
		s.Password = *a.Secret
		s.focusID = a.UID
	} else {
		// No screenshot if UI Automation cannot identify the focused control.
		s.Password = true
		s.Title = "Cửa sổ được bảo vệ"
		s.Tree = "Chưa xác minh được ô nhập trên màn hình."
		// Keep UIA failures local until an action actually needs this control.
		// A missing tree must not prevent opening a different app or website.
		if e != nil {
			s.accessErr = fmt.Errorf("UI Automation: %w", e)
		} else {
			s.accessErr = errors.New("UI Automation không trả đủ IsPassword và RuntimeId của ô đang chọn. Đã chặn nhập liệu.")
		}
		return s, nil
	}
	if s.Password {
		return screen{}, errors.New("Đang ở ô mật khẩu. Không chụp ảnh hoặc nhập liệu.")
	}
	if ctx.Err() != nil || active() != w.handle || !sameWindow(w, inspectWindow(active())) {
		return screen{}, errFocus
	}
	if err = capture(&s); err != nil {
		return screen{}, err
	}
	now := inspectWindow(active())
	if ctx.Err() != nil || !sameWindow(w, now) || w.title != now.title {
		return screen{}, errFocus
	}
	return s, nil
}
