package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// Resolve only fixed install folders, never search the working directory or PATH.
func installed(env, sub string) string {
	dir := os.Getenv(env)
	if !filepath.IsAbs(dir) {
		return ""
	}
	path := filepath.Join(dir, sub)
	if f, err := os.Stat(path); err == nil && f.Mode().IsRegular() {
		return path
	}
	return ""
}
func startKnown(path string, args ...string) error {
	if path == "" {
		return errors.New("Thiếu đường dẫn ứng dụng.")
	}
	cmd := exec.Command(path, args...)
	cmd.Dir = filepath.Dir(path)
	if err := cmd.Start(); err != nil {
		return desktopFailure("CreateProcessW", err)
	}
	_ = cmd.Process.Release()
	return nil
}
func openShellTarget(link string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := ole32.NewProc("CoInitializeEx").Call(0, 6)
	if int32(hr) >= 0 {
		defer ole32.NewProc("CoUninitialize").Call()
	}
	p, err := syscall.UTF16PtrFromString(link)
	if err != nil {
		return desktopFailure("UTF16PtrFromString", err)
	}
	n, _, last := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0, 0, uintptr(unsafe.Pointer(p)), 0, 0, 1)
	if n <= 32 {
		op := fmt.Sprintf("ShellExecuteW (mã %d)", n)
		if n == uintptr(syscall.ERROR_ACCESS_DENIED) {
			last = syscall.ERROR_ACCESS_DENIED
		}
		return desktopFailure(op, last)
	}
	return nil
}
func chromeInstall() string {
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)", "LOCALAPPDATA"} {
		if path := installed(env, "Google\\Chrome\\Application\\chrome.exe"); path != "" {
			return path
		}
	}
	return ""
}
func edgeInstall() string {
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		if p := installed(env, "Microsoft\\Edge\\Application\\msedge.exe"); p != "" {
			return p
		}
	}
	return ""
}

// Preserve the desktop default when Chrome is unavailable. When Windows
// already associates HTTP with Edge, request a dedicated Edge window too.
// Never execute the string returned by the association lookup.
func defaultEdgePath() string {
	installedEdge := edgeInstall()
	if installedEdge == "" {
		return ""
	}
	scheme, _ := syscall.UTF16PtrFromString("http")
	var buf [32768]uint16
	n := uint32(len(buf))
	api := syscall.NewLazyDLL("shlwapi.dll").NewProc("AssocQueryStringW")
	if api.Find() != nil {
		return ""
	}
	hr, _, _ := api.Call(0x1000, 2, uintptr(unsafe.Pointer(scheme)), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	if hr == 0 && strings.EqualFold(syscall.UTF16ToString(buf[:]), installedEdge) {
		return installedEdge
	}
	return ""
}
func knownInstall(name string) string {
	switch keyName(name) {
	case "chrome":
		return chromeInstall()
	case "edge":
		return edgeInstall()
	case "zalo":
		for _, env := range []string{"LOCALAPPDATA", "ProgramFiles", "ProgramFiles(x86)"} {
			for _, sub := range []string{"Programs\\Zalo\\Zalo.exe", "Zalo\\Zalo.exe"} {
				if p := installed(env, sub); p != "" {
					return p
				}
			}
		}
	}
	return ""
}
func launchQuick(parent context.Context, q quickIntent) string {
	if parent.Err() != nil {
		return "Đã hủy lệnh."
	}
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()
	if closeBrowserIntent(q) {
		return lastBrowser.close(ctx, q, browserDesktop())
	}
	name := q.targetName()
	var launchErr error
	search := (q.app == "youtube" || q.app == "google") && q.query != ""
	if !search && q.app != "play" && q.app != "site" && q.app != "link" {
		if blockedProgram(name) {
			return "ChatAI không điều khiển tiện ích hệ thống hoặc trình chạy lệnh."
		}
		link, ambiguous := matchShortcut(name, scanShortcuts(ctx, programRoots()))
		if ambiguous {
			return "Có nhiều ứng dụng trùng tên. Hãy nói đầy đủ tên trong Start Menu."
		}
		app := resolveApp(link)
		if app.file == "" {
			if p := knownInstall(name); p != "" {
				app = appLink{path: p, process: windowKey(p)}
			}
		}
		if ctx.Err() != nil {
			return "Đã hủy lệnh."
		}
		if q.app == "close" {
			if link.path != "" && strings.ReplaceAll(keyName(name), " ", "") != strings.ReplaceAll(keyName(link.name), " ", "") {
				return "Hãy dùng tên đầy đủ của ứng dụng trong Start Menu để đóng đúng cửa sổ."
			}
			if app.process == "chrome" && keyName(name) != "chrome" || app.process == "edge" && keyName(name) != "edge" {
				return "Ứng dụng dùng chung trình duyệt. Hãy chọn đúng cửa sổ rồi đóng thủ công."
			}
			return closeDesktop(ctx, q, app)
		}
		// Browser shortcuts and installed web apps may reuse an unrelated
		// Chrome instance. Route known sites through our tracked URL launcher.
		if (app.process == "chrome" || app.process == "msedge" || app.process == "edge") && namedWebsite(name) != "" {
			app = appLink{}
		}
		if app.path != "" || app.file != "" {
			before := windowsNow()
			if ctx.Err() != nil {
				return "Đã hủy lệnh."
			}
			browserApp := (keyName(name) == "chrome" || keyName(name) == "edge") && app.path != "" && windowKey(app.path) == keyName(name)
			if browserApp {
				launchErr = startKnown(app.path, "--new-window")
			} else if app.file != "" {
				launchErr = openShellTarget(app.file)
			} else {
				launchErr = startKnown(app.path)
			}
			if launchErr == nil {
				title := link.name
				if title == "" {
					title = map[string]string{"zalo": "Zalo", "chrome": "Chrome", "edge": "Edge"}[keyName(name)]
				}
				if browserApp {
					if !lastBrowser.remember(ctx, browserDesktop(), before, app.path, nil) {
						return "Đã yêu cầu mở " + title + ". Chưa xác nhận được cửa sổ mới."
					}
				} else if !focusAfter(ctx, before, app.path, app.process, false) {
					return "Đã yêu cầu mở " + title + ". Chưa xác nhận được cửa sổ phía trước."
				}
				return "Đã mở " + title + "."
			}
		}
		if link.path != "" && namedWebsite(name) == "" && keyName(name) != "chrome" {
			if launchErr != nil {
				return launchErr.Error()
			}
			return "Không thể mở an toàn lối tắt này. Hãy kiểm tra trong Start Menu."
		}
		if keyName(name) == "chrome" {
			q = quickIntent{"chrome", ""}
		}
	}
	target := navigation(ctx, webClient, q)
	if ctx.Err() != nil {
		return "Đã hủy lệnh."
	}
	if target.link == "" || !strings.HasPrefix(strings.ToLower(target.link), "https://") {
		if launchErr != nil {
			return launchErr.Error()
		}
		return "Không xác định được địa chỉ web phù hợp."
	}
	before := windowsNow()
	if ctx.Err() != nil {
		return "Đã hủy lệnh."
	}
	hop := browserLaunches.issue(target.link)
	if hop == nil {
		return "Không xác định được địa chỉ web phù hợp."
	}
	path := chromeInstall()
	if path == "" {
		path = defaultEdgePath()
	}
	var browserErr error
	if path != "" {
		browserErr = startKnown(path, "--new-window", hop.address())
	}
	if path == "" || browserErr != nil {
		path = ""
		if err := openShellTarget(hop.address()); err != nil {
			browserLaunches.remove(hop.key)
			if browserErr != nil {
				return fmt.Sprintf("Không mở được trình duyệt. %v. %v", browserErr, err)
			}
			return "Không mở được trình duyệt. " + err.Error()
		}
	}
	if !lastBrowser.remember(ctx, browserDesktop(), before, path, hop) {
		return target.message + " Chưa xác nhận được cửa sổ phía trước."
	}
	return target.message
}
