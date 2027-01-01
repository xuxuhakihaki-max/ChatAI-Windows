package main

import (
	"context"
	"strings"
	"time"
)

// Access is serialized by quickGate across PC, voice and paired devices.
// No navigation history, page contents or browser credentials are persisted.
type browserMemory struct {
	opened    bool // attempted a browser launch in this session
	closed    bool // consume Ctrl+W once; a repeat must never fall through
	browser   string
	window    desktopWindow
	tabID     string
	dedicated bool
}

var lastBrowser browserMemory

type browserTab struct {
	id, title string
	selected  bool
}
type browserOps struct {
	list        func() []desktopWindow
	active      func() uintptr
	inspect     func(uintptr) desktopWindow
	activate    func(context.Context, desktopWindow) bool
	tabs        func(context.Context, desktopWindow, string) []browserTab
	shortcut    func(context.Context, desktopWindow) bool
	closeWindow func(context.Context, desktopWindow) bool
}

func browserName(w desktopWindow) string {
	switch windowKey(w.path) {
	case "chrome":
		return "Chrome"
	case "edge":
		return "Edge"
	case "firefox":
		return "Firefox"
	}
	return imageName(w.path)
}
func viable(w desktopWindow) bool { return w.safeApp() && w.browser() && !w.chatTab() }
func sameBrowser(a, b desktopWindow) bool {
	return sameWindow(a, b) && a.class == b.class && a.browser() && a.safeApp()
}
func protectedPage(title string) bool {
	t := strings.ToLower(strings.TrimSpace(title))
	return t == "chatai" || strings.Contains(t, "· chatai") || strings.Contains(t, "chatai ·") || strings.HasPrefix(t, "chatai -") || strings.Contains(t, "chatai windows")
}
func selectedTab(tabs []browserTab) (browserTab, bool) {
	var out browserTab
	for _, t := range tabs {
		if !t.selected {
			continue
		}
		if out.id != "" || t.id == "" {
			return browserTab{}, false
		}
		out = t
	}
	return out, out.id != ""
}
func hasTab(tabs []browserTab, id string) bool {
	for _, t := range tabs {
		if t.id == id && id != "" {
			return true
		}
	}
	return false
}

// The random title, not the first window in Z order, identifies a launched URL.
// For an explicit browser launch without a URL accept a single new window only.
func launchedWindow(before, after []desktopWindow, path, marker string) (desktopWindow, bool) {
	var found desktopWindow
	fresh := false
	for _, w := range after {
		if !viable(w) || path != "" && !strings.EqualFold(path, w.path) {
			continue
		}
		newWindow := true
		for _, old := range before {
			if sameWindow(old, w) {
				newWindow = false
				break
			}
		}
		if marker != "" {
			if !strings.Contains(w.title, marker) {
				continue
			}
		} else if !newWindow {
			continue
		}
		if found.handle != 0 {
			return desktopWindow{}, false
		}
		found = w
		fresh = newWindow
	}
	return found, fresh
}

func (m *browserMemory) remember(ctx context.Context, ops browserOps, before []desktopWindow, path string, hop *webHop) bool {
	*m = browserMemory{opened: true}
	marker := ""
	if hop != nil {
		marker = hop.marker()
		defer hop.proceed()
	}
	watch, stop := context.WithTimeout(ctx, 5*time.Second)
	defer stop()
	for waitDesktop(watch, 60*time.Millisecond) {
		w, fresh := launchedWindow(before, ops.list(), path, marker)
		if w.handle == 0 {
			continue
		}
		m.window = w
		m.dedicated = fresh
		m.browser = browserName(w)
		// Ask UI Automation for the selected tab while the nonce is still visible.
		probe, cancel := context.WithTimeout(watch, 1250*time.Millisecond)
		for {
			tab, ok := selectedTab(ops.tabs(probe, w, ""))
			now := ops.inspect(w.handle)
			if !sameBrowser(now, w) {
				cancel()
				m.window = desktopWindow{}
				return false
			}
			if ok && !protectedPage(tab.title) && (marker == "" || strings.Contains(tab.title, marker)) {
				m.tabID = tab.id
				break
			}
			if marker == "" || !strings.Contains(now.title, marker) || !waitDesktop(probe, 85*time.Millisecond) {
				break
			}
		}
		cancel()
		if hop != nil {
			hop.proceed()
		}
		front := ops.activate(watch, w)
		if m.tabID == "" && fresh && marker != "" {
			// Legacy providers without a tab ID: only a newly-created window with
			// a settled title qualifies for the conservative exact-title fallback.
			m.window.title = ""
			prev := ""
			for i := 0; i < 11 && waitDesktop(watch, 110*time.Millisecond); i++ {
				v := ops.inspect(w.handle)
				if !sameBrowser(v, w) || !viable(v) {
					break
				}
				if v.title != "" && !strings.Contains(v.title, marker) && v.title == prev {
					m.window.title = v.title
					break
				}
				prev = v.title
			}
		}
		return front
	}
	return false
}

func closeBrowserIntent(q quickIntent) bool {
	b := keyName(q.query)
	return q.app == "tab" || q.app == "browser" || q.app == "close" && (b == "chrome" || b == "edge")
}

// A known, missing target is not permission to close some other browser.
// A named command can target a different browser than the last one opened.
func (m browserMemory) choose(q quickIntent, rows []desktopWindow, front uintptr) (desktopWindow, bool) {
	name := ""
	if q.app == "close" {
		name = keyName(q.query)
	}
	if m.opened && (name == "" || windowKey(m.window.path) == name) {
		if q.app == "tab" && m.closed {
			return desktopWindow{}, false
		}
		for _, w := range rows {
			if sameBrowser(w, m.window) {
				return w, true
			}
		}
		return desktopWindow{}, false
	}
	if q.app == "tab" && q.query == "recent" {
		return desktopWindow{}, false
	}
	var only desktopWindow
	count := 0
	for _, w := range rows {
		if !viable(w) || name != "" && windowKey(w.path) != name {
			continue
		}
		if w.handle == front {
			return w, false
		}
		count++
		only = w
	}
	if count != 1 {
		return desktopWindow{}, false
	}
	return only, false
}

const noTarget = "Chưa xác định được đúng cửa sổ trình duyệt. Hãy chọn cửa sổ cần đóng."
const changedTab = "Tab đã thay đổi hoặc không còn mở. ChatAI chưa gửi Ctrl+W."
const protectChat = "Cửa sổ này có ChatAI. Hãy đóng riêng tab web để giữ cuộc trò chuyện."

func (m *browserMemory) close(ctx context.Context, q quickIntent, ops browserOps) string {
	if ctx.Err() != nil {
		return "Đã hủy lệnh."
	}
	w, saved := m.choose(q, ops.list(), ops.active())
	if w.handle == 0 {
		if q.app == "tab" && (q.query == "recent" || m.opened) {
			return "Không còn xác định được tab vừa mở. Không đóng tab khác."
		}
		return noTarget
	}
	if q.app != "tab" {
		if w.chatTab() {
			return protectChat
		}
		tabs := ops.tabs(ctx, w, "")
		for _, t := range tabs {
			if protectedPage(t.title) {
				return protectChat
			}
		}
		now := ops.inspect(w.handle)
		if ctx.Err() != nil || !sameBrowser(now, w) || now.chatTab() || now.title != w.title {
			return noTarget
		}
		if !ops.closeWindow(ctx, now) {
			return "Windows chưa cho phép đóng cửa sổ này."
		}
		if saved {
			m.closed = true
		}
		return "Đã gửi yêu cầu đóng cửa sổ " + browserName(w) + "."
	}
	if !saved && w.chatTab() {
		return protectChat
	}
	if !ops.activate(ctx, w) {
		return "Windows chưa đưa được " + browserName(w) + " lên trước. Chưa gửi Ctrl+W."
	}
	if ctx.Err() != nil || ops.active() != w.handle {
		return changedTab
	}
	now := ops.inspect(w.handle)
	if !sameBrowser(now, w) {
		return changedTab
	}
	var id string
	if saved {
		id = m.tabID
	}
	if id != "" {
		tabs := ops.tabs(ctx, now, "")
		if !hasTab(tabs, id) {
			return changedTab
		}
		current, ok := selectedTab(tabs)
		if !ok || current.id != id {
			if ctx.Err() != nil || ops.active() != w.handle {
				return changedTab
			}
			tabs = ops.tabs(ctx, now, id)
			current, ok = selectedTab(tabs)
		}
		if !ok || current.id != id || protectedPage(current.title) {
			return changedTab
		}
		// Check the tab again between two snapshots. A switch while focus is
		// settling must not turn an earlier selection into a blind shortcut.
		beforeKeys := ops.inspect(w.handle)
		if !sameBrowser(beforeKeys, w) || beforeKeys.chatTab() || ops.active() != w.handle {
			return changedTab
		}
		stable, ok := selectedTab(ops.tabs(ctx, beforeKeys, ""))
		now = ops.inspect(w.handle)
		if !ok || stable.id != id || protectedPage(stable.title) || !sameBrowser(now, w) || beforeKeys.title != now.title {
			return changedTab
		}
	} else if saved {
		if !m.dedicated || m.window.title == "" || now.title != m.window.title || len(ops.tabs(ctx, now, "")) > 1 {
			return changedTab
		}
	} else if now.title != w.title {
		return changedTab
	}
	if !viable(now) || ctx.Err() != nil || ops.active() != now.handle || !ops.shortcut(ctx, now) {
		return changedTab
	}
	if saved {
		m.closed = true
	}
	return "Đã gửi lệnh đóng tab trên " + browserName(now) + "."
}

func waitDesktop(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}
