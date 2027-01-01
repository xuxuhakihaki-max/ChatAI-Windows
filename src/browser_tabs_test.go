package main

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestBrowserUtterances(t *testing.T) {
	for want, lines := range map[quickIntent][]string{
		{"tab", ""}:         {"đóng web", "Tắt web!", "đóng trang web", "Tắt trang web.", "tắt tab", "ĐÓNG TAB", "dong web", "hay tat trang web", "đóng web đi", "Đóng tab này."},
		{"tab", "recent"}:   {"đóng tab vừa mở", "tat tab vua mo", "tắt trang web vừa mở.", "Đóng tab vừa mở giúp mình", "đóng tab mới mở"},
		{"browser", ""}:     {"tắt trình duyệt", "đóng trình duyệt", "Tắt hẳn trình duyệt!", "tat han trinh duyet", "đóng cửa sổ trình duyệt"},
		{"close", "Chrome"}: {"đóng Chrome", "tắt hẳn Google Chrome", "tắt trình duyệt Chrome"},
		{"close", "Edge"}:   {"đóng Edge", "tắt hẳn Edge", "đóng trình duyệt Microsoft Edge"},
	} {
		for _, line := range lines {
			got, ok := parseQuick(line)
			if !ok || got != want || !closeBrowserIntent(got) {
				t.Errorf("%q: got %+v, need %+v", line, got, want)
			}
		}
	}
	for _, line := range []string{"đóng web rồi mở Zalo", "cách đóng tab", "tắt web và đóng Chrome", "đóng tab vừa mở có được không", "đóng Chrome;calc", "đóng web\nmở Google", "đóng tất cả", "đóng trình duyệt lạ", "đóng web --flag", "mở ứng dụng ChatAI", "Tắt máy", "đóng file a.exe", "đóng Zalo", "đóng cửa nhà", "đóng Chrome/Edge"} {
		if got, ok := parseQuick(line); ok && closeBrowserIntent(got) {
			t.Error("unexpected close", line, got)
		}
	}
}
func TestBrowserOpenHTTPS(t *testing.T) {
	s := "https://vnexpress.net/bai-viet-123.html?a=1&b=2#doc"
	q, ok := parseQuick("mở " + s)
	if !ok || q.app != "link" || navigation(t.Context(), nil, q).link != s {
		t.Fatal(q)
	}
	for _, bad := range []string{"http://example.com", "https://127.0.0.1/foo", "https://user@example.com/a", "file:///cmd", "https://example.com/a.exe", "https://example.com:91/a", "https://example.com/abc\\xyz", "https://localhost", "https://example.com/a\nmở Chrome"} {
		if q, ok := parseQuick("mở " + bad); ok {
			t.Error(bad, q)
		}
	}
}
func TestBrowserOneUseMarker(t *testing.T) {
	a := &app{}
	h := browserLaunches.issue("https://example.com/?t=one&v=%3Cscript%3E")
	if h == nil {
		t.Fatal("no launch")
	}
	defer browserLaunches.remove(h.key)
	get := func(target string, remote string) *httptest.ResponseRecorder {
		r := endpointRequest(httptest.NewRequest("GET", target, nil), addr, remote)
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		return w
	}
	const pc = "127.0.0.1:42243"
	if get(h.address(), "192.168.1.22:48000").Code == 200 || get(h.address()+"/ready", pc).Code != 404 || get(h.address()+"?url=https://other.org", pc).Code != 404 {
		t.Fatal("exposed hop")
	}
	w := get(h.address(), pc)
	if w.Code != 200 || !strings.Contains(w.Body.String(), h.marker()) || !strings.Contains(w.Body.String(), "one&amp;v=") || w.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Fatal("broken marker")
	}
	if get(h.address(), pc).Code != 404 {
		t.Fatal("replayed")
	}
	h.proceed()
	if get(h.address()+"/ready", pc).Code != 204 || get(h.address()+"/ready", pc).Code != 404 {
		t.Fatal("not consumed")
	}
}
func browserFixture(t *testing.T) (desktopWindow, desktopWindow, desktopWindow) {
	t.Helper()
	p := t.TempDir()
	chrome := desktopWindow{41, 25, filepath.Join(p, "chrome.exe"), "YouTube - Google Chrome", "Chrome_WidgetWin_1"}
	edge := desktopWindow{51, 42, filepath.Join(p, "msedge.exe"), "News - Microsoft Edge", "Chrome_WidgetWin_1"}
	chat := chrome
	chat.handle = 80
	chat.title = "Nháp · ChatAI - Google Chrome"
	return chrome, edge, chat
}
func TestBrowserWindowCapture(t *testing.T) {
	chrome, edge, chat := browserFixture(t)
	before := []desktopWindow{chat, chrome}
	chrome.title = "CA-123 - Google Chrome"
	rows := []desktopWindow{edge, chat, chrome}
	if w, fresh := launchedWindow(before, rows, "", "CA-123"); fresh || w != chrome {
		t.Error("reused window", w)
	}
	if w, fresh := launchedWindow(before, rows, edge.path, ""); !fresh || w != edge {
		t.Error("new window", w)
	}
	if w, _ := launchedWindow(before, rows, edge.path, "CA-123"); w.handle != 0 {
		t.Error("wrong path")
	}
	if w, _ := launchedWindow(nil, rows, "", ""); w.handle != 0 {
		t.Error("ambiguous target")
	}
	if w, _ := launchedWindow(before, []desktopWindow{chat}, "", "ChatAI"); w.handle != 0 {
		t.Error("selected ChatAI")
	}
}
func TestBrowserTrackingLifecycle(t *testing.T) {
	chrome, edge, chat := browserFixture(t)
	hop := browserLaunches.issue("https://www.youtube.com/")
	defer browserLaunches.remove(hop.key)
	chrome.title = hop.marker() + " - Google Chrome"
	rows := []desktopWindow{chat, edge, chrome}
	m := browserMemory{}
	front := edge.handle
	seq := ""
	selected := "T1"
	ops := browserOps{
		list:   func() []desktopWindow { return rows },
		active: func() uintptr { return front },
		inspect: func(h uintptr) desktopWindow {
			if h != chrome.handle {
				t.Fatal("wrong handle")
			}
			return chrome
		},
		activate: func(_ context.Context, w desktopWindow) bool {
			if w.handle != chrome.handle {
				t.Fatal("activated different browser")
			}
			seq += "focus "
			front = w.handle
			return true
		},
		tabs: func(_ context.Context, _ desktopWindow, id string) []browserTab {
			if id != "" {
				seq += "select "
				selected = id
				chrome.title = "Changed after loading - Google Chrome"
			}
			return []browserTab{{"T1", chrome.title, selected == "T1"}, {"T2", "Elsewhere", selected == "T2"}}
		},
		shortcut: func(_ context.Context, w desktopWindow) bool {
			if selected != "T1" || w.handle != front || w != chrome {
				t.Fatal("misdirected Ctrl+W")
			}
			seq += "keys "
			return true
		},
	}
	if !m.remember(t.Context(), ops, []desktopWindow{chat, edge}, chrome.path, hop) || m.tabID != "T1" || !m.dedicated || m.browser != "Chrome" {
		t.Fatal(m)
	}
	select {
	case <-hop.ready:
	default:
		t.Fatal("did not release marker")
	}
	chrome.title = "Elsewhere - Google Chrome"
	rows[2] = chrome
	selected = "T2"
	front = edge.handle
	seq = ""
	q, _ := parseQuick("đóng tab vừa mở")
	result := m.close(t.Context(), q, ops)
	if !m.closed || seq != "focus select keys " {
		t.Fatal(seq, result)
	}
	m.close(t.Context(), quickIntent{"tab", ""}, ops)
	if seq != "focus select keys " {
		t.Fatal("repeated Ctrl+W")
	}
}
func TestBrowserCloseFailSafe(t *testing.T) {
	chrome, edge, chat := browserFixture(t)
	for _, label := range []string{"gone", "recycled", "moved", "noFocus", "lostFocus", "otherTab", "lostTab", "chat", "canceled", "changedTitle", "ambiguous", "noRecent", "protected", "previouslyClosed", "unsupported"} {
		t.Run(label, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			m := browserMemory{opened: true, window: chrome, tabID: "one", dedicated: true}
			actual := chrome
			front := edge.handle
			q := quickIntent{"tab", "recent"}
			switch label {
			case "gone":
				actual = edge
			case "recycled":
				actual.pid++
			case "moved":
				actual.path = edge.path
			case "chat":
				actual.title = chat.title
			case "changedTitle":
				m.tabID = ""
				actual.title = "Different"
			case "unsupported":
				m.tabID = ""
				m.dedicated = false
			case "ambiguous":
				q.query = ""
				m = browserMemory{}
				front = chat.handle
			case "noRecent":
				m = browserMemory{}
			case "canceled":
				cancel()
			case "protected":
				q = quickIntent{"close", "Chrome"}
			case "previouslyClosed":
				m.closed = true
			}
			ops := browserOps{
				list:     func() []desktopWindow { return []desktopWindow{edge, chat, actual} },
				active:   func() uintptr { return front },
				activate: func(ctx context.Context, w desktopWindow) bool { front = w.handle; return label != "noFocus" },
				inspect:  func(h uintptr) desktopWindow { return actual },
				tabs: func(ctx context.Context, w desktopWindow, id string) []browserTab {
					if label == "lostFocus" {
						front = edge.handle
					}
					if label == "lostTab" {
						return []browserTab{{"two", "Else", true}}
					}
					if label == "otherTab" {
						return []browserTab{{"one", "Original", false}, {"two", "Else", true}}
					}
					return []browserTab{{"one", "Original", true}, {"two", chat.title, false}}
				},
				shortcut:    func(context.Context, desktopWindow) bool { t.Fatal("unexpected Ctrl+W"); return false },
				closeWindow: func(context.Context, desktopWindow) bool { t.Fatal("unexpected window close"); return false },
			}
			m.close(ctx, q, ops)
		})
	}
}
func TestBrowserCloseWholeWindow(t *testing.T) {
	chrome, edge, chat := browserFixture(t)
	for line, target := range map[string]desktopWindow{"tắt hẳn trình duyệt": chrome, "tắt trình duyệt": chrome, "đóng Chrome": chrome, "đóng Edge": edge, "đóng Microsoft Edge": edge} {
		m := browserMemory{opened: true, window: chrome}
		closed := 0
		ops := browserOps{
			list:   func() []desktopWindow { return []desktopWindow{edge, chat, chrome} },
			active: func() uintptr { return edge.handle },
			inspect: func(h uintptr) desktopWindow {
				if h != target.handle {
					t.Fatal("incorrect target")
				}
				return target
			},
			tabs:        func(context.Context, desktopWindow, string) []browserTab { return []browserTab{{"x", "News", true}} },
			closeWindow: func(_ context.Context, w desktopWindow) bool { closed++; return w == target },
		}
		q, _ := parseQuick(line)
		result := m.close(t.Context(), q, ops)
		if closed != 1 || !strings.Contains(result, browserName(target)) {
			t.Error(line, result)
		}
	}
}

func TestBrowserSpeechCorrection(t *testing.T) {
	for _, pair := range []struct{ first, second, want string }{
		{"Đóng quét.", "Dong web.", "Đóng web."},
		{"Đóng táp vừa mở.", "Dong tab vua mở.", "Đóng tab vừa mở."},
		{"Đóng cờ rồn.", "Đóng cờ rung.", "Đóng Chrome."},
		{"Đóng mai cửa RooSop X.", "Đóng Mai cửa rô sắp X.", "Đóng Edge."},
		{"Đóng mai cửa RooSop X.", "Đóng Chrome.", "Đóng mai cửa RooSop X."},
		{"Đống trang web.", "Dong trang web.", "Đóng trang web."},
		{"Tắt hẵng trình yệt.", "Tát hẳn trình duyệt.", "Tắt hẳn trình duyệt."},
		{"Đóng quét.", "Đóng Chrome.", "Đóng quét."},
		{"Đóng quét.", "Đóng quét.", "Đóng quét."},
		{"Đóng cờ rồn.", "Mở Chrome.", "Đóng cờ rồn."},
		{"Tắt táp.", "Tắt tab rồi tắt Chrome.", "Tắt táp."},
	} {
		got := refineBrowserSpeech(pair.first, func() (string, error) { return pair.second, nil })
		if got != pair.want {
			t.Errorf("%q: got %q", pair.first, got)
		}
	}
	for _, input := range []string{"Đóng web.", "Đóng Chrome.", "Đóng tab vừa mở.", "Đóng Microsoft Edge", "Tắt trình duyệt", "Mở YouTube", "Đồng át.", "Đóng X.", "Thời tiết ở Hà Nội", "Hướng dẫn đóng web", "Đóng quét rồi mở Google", "Đóng quét\nĐóng Chrome"} {
		got := refineBrowserSpeech(input, func() (string, error) { t.Fatal("unexpected second recognition: " + input); return "", nil })
		if got != input {
			t.Error(input, got)
		}
	}
}
func TestBrowserNoHistoryAndTitleFallback(t *testing.T) {
	chrome, edge, chat := browserFixture(t)
	m := browserMemory{}
	q := quickIntent{"tab", ""}
	if w, _ := m.choose(q, []desktopWindow{chat, chrome, edge}, edge.handle); w != edge {
		t.Fatal("foreground should win")
	}
	if w, _ := m.choose(q, []desktopWindow{chat, chrome}, chat.handle); w != chrome {
		t.Fatal("single browser")
	}
	if w, _ := m.choose(q, []desktopWindow{chat, chrome, edge}, chat.handle); w.handle != 0 {
		t.Fatal("ambiguous")
	}
	m = browserMemory{opened: true, window: chrome, dedicated: true}
	sent := 0
	ops := browserOps{list: func() []desktopWindow { return []desktopWindow{edge, chrome} }, active: func() uintptr { return chrome.handle }, activate: func(context.Context, desktopWindow) bool { return true }, inspect: func(uintptr) desktopWindow { return chrome }, tabs: func(context.Context, desktopWindow, string) []browserTab { return nil }, shortcut: func(context.Context, desktopWindow) bool { sent++; return true }}
	m.close(t.Context(), q, ops)
	if sent != 1 || !m.closed {
		t.Fatal("new dedicated window with stable title")
	}
}
