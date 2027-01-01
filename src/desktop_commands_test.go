package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDesktopUtterances(t *testing.T) {
	for text, want := range map[string]quickIntent{
		"mở bài nhạc Bình minh trên YouTube":  {"play", "Bình minh"},
		"Phát Python C++ & C# trên You Tube.": {"play", "Python C++ & C#"},
		"Bật Hướng dẫn số 1 YouTube!":         {"play", "Hướng dẫn số 1"},
		"mở video Học Go trên youtube":        {"play", "Học Go"},
		"Mở trang chủ NVIDIA":                 {"site", "NVIDIA"},
		"mở web kiểm tra tốc độ mạng":         {"site", "kiểm tra tốc độ mạng"},
		"Mở ứng dụng Visual Studio Code":      {"open", "Visual Studio Code"},
		"Mở abc.com.":                         {"site", "abc.com"}, "Hãy mở www.abc.com": {"site", "www.abc.com"},
		"mở Shopee": {"open", "Shopee"}, "mở Facebook": {"open", "Facebook"},
		"đóng tab": {"tab", ""}, "Đóng tab này!": {"tab", ""}, "Tắt tab hiện tại.": {"tab", ""},
		"Tắt Zalo": {"close", "Zalo"}, "đóng ứng dụng Chrome": {"close", "Chrome"},
	} {
		got, ok := parseQuick(text)
		if !ok || got != want {
			t.Errorf("%q = %#v", text, got)
		}
	}
}
func TestDesktopRejectsCommands(t *testing.T) {
	for _, text := range []string{"đóng tab rồi mở Zalo", "tắt máy", "mở C:\\abc.lnk", "mở demo.ps1", "Mở mail@domain.com", "mở localhost.local", "mở 127.0.0.1", "mở file a.txt", "mở Zalo & calc", "đóng Chrome; tắt app", "mở trang chủ", "mở YouTube\nđóng tab", "mở rộng phần giải thích", "mở khoá như thế nào", "mở exe --flag", "tắt app.exe", "đóng tất cả", "đóng tab này và mở Google"} {
		if got, ok := parseQuick(text); ok {
			t.Errorf("%q: %+v", text, got)
		}
	}
}
func TestVideoResultOrder(t *testing.T) {
	const prefix = "var ytInitialData = " + `{"contents":{"twoColumnSearchResultsRenderer":{"primaryContents":{"sectionListRenderer":{"contents":[{"itemSectionRenderer":{"contents":[`
	const end = `]}}]}}}}};`
	const skip = `{"adSlotRenderer":{"videoRenderer":{"videoId":"advert12345"}}},{"playlistRenderer":{"videoId":"fakeAAAAAAA"}},{"videoRenderer":{"videoId":"a/b?c123456"}},`
	const valid = `{"videoRenderer":{"videoId":"A23-b_56789"}},{"videoRenderer":{"videoId":"B23-b_56789"}}`
	const modern = `{"lockupViewModel":{"contentType":"LOCKUP_CONTENT_TYPE_VIDEO","contentId":"C23-b_56789"}},`
	for input, want := range map[string]string{
		prefix + skip + valid + end: "A23-b_56789", prefix + modern + valid + end: "C23-b_56789",
		strings.Replace(prefix+valid+end, "var ytInitialData", "window[\"ytInitialData\"]", 1): "A23-b_56789",
		"<a id='video-title' href='/watch?v=L1234567890&amp;t=1'>Video</a>":                    "L1234567890",
		"<a href='/watch?v=L1234567890'>Ad</a>":                                                "", "<a id='video-title' href='https://evil.org/watch?v=L1234567890'>Other</a>": "",
		valid: "", prefix + skip + end: "", "consent required": "",
	} {
		if got := youtubeID([]byte(input)); got != want {
			t.Errorf("got %q, expected %q", got, want)
		}
	}
}
func navClient(run func(*http.Request) string) *http.Client {
	return &http.Client{Transport: searchFixture(func(r *http.Request) (*http.Response, error) {
		body := run(r)
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/html; charset=UTF-8"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
}
func TestNavigationNoUnwantedSearch(t *testing.T) {
	c := navClient(func(r *http.Request) string { t.Fatal("unexpected lookup", r.URL.Host); return "" })
	for cmd, host := range map[string]string{"mở trang Facebook": "www.facebook.com", "mở Tiktok": "www.tiktok.com", "mở Shopee": "shopee.vn", "mở Gmail": "mail.google.com", "mở Google": "www.google.com", "Mở YouTube": "www.youtube.com", "mở abc.com": "abc.com", "mở Zalo": "chat.zalo.me", "tìm trên YouTube Học Go": "www.youtube.com"} {
		q, ok := parseQuick(cmd)
		v := navigation(context.Background(), c, q)
		u, e := url.Parse(v.link)
		if !ok || e != nil || u.Host != host || u.Scheme != "https" {
			t.Error(cmd, v)
		}
		if strings.HasPrefix(cmd, "tìm") && (u.Path != "/results" || u.Query().Get("search_query") != "Học Go") {
			t.Fatal(u)
		}
	}
}
func TestNavigationVideoAndFallback(t *testing.T) {
	q, _ := parseQuick("phát Lập trình C++ & Go trên youtube")
	calls := 0
	c := navClient(func(r *http.Request) string {
		calls++
		if r.URL.Host != "www.youtube.com" || r.URL.Path != "/results" || len(r.URL.Query()) != 1 || r.URL.Query().Get("search_query") != "Lập trình C++ & Go" {
			t.Fatal(r.URL)
		}
		if calls == 1 {
			return "<a id='video-title' href='/watch?v=L1234567890&amp;t=1'>Learn</a>"
		}
		return "<html>none</html>"
	})
	if v := navigation(context.Background(), c, q); v.link != "https://www.youtube.com/watch?v=L1234567890" {
		t.Error(v)
	}
	if v := navigation(context.Background(), c, q); v.link != q.website() {
		t.Error(v)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if v := navigation(ctx, c, q); v.link != "" || calls != 2 {
		t.Error(v, calls)
	}
}
func TestNavigationWebsiteAndFallback(t *testing.T) {
	q, _ := parseQuick("Mở trang chủ NVIDIA")
	c := navClient(func(r *http.Request) string {
		if r.URL.Host != "html.duckduckgo.com" || r.URL.Query().Get("q") != "NVIDIA" {
			t.Fatal(r.URL)
		}
		return "<a class='result__a result__a--ad' href='https://ad.vn'>ad</a>" + card("file:///ignore", "skip", "") + card("https://localhost", "skip", "") + card("https://192.168.1.1/", "skip", "") + card("https://evil.org/file.exe", "skip", "") + "<a class='result__a' href='//duckduckgo.com/l/?uddg=https%3A%2F%2Fwww.nvidia.com%2Fvi-vn%2F'>one</a>" + card("https://other.vn", "two", "")
	})
	if v := navigation(context.Background(), c, q); v.link != "https://www.nvidia.com/vi-vn/" {
		t.Error(v)
	}
	fail := &http.Client{Transport: searchFixture(func(r *http.Request) (*http.Response, error) { return nil, errors.New("offline") })}
	if v := navigation(context.Background(), fail, q); v.link != "https://duckduckgo.com/?q=NVIDIA" {
		t.Error(v)
	}
}
func TestStartMenuScanAndSelection(t *testing.T) {
	ctx := context.Background()
	for _, key := range []string{"APPDATA", "ProgramData"} {
		t.Setenv(key, t.TempDir())
	}
	roots := programRoots()
	if len(roots) != 2 {
		t.Fatal(roots)
	}
	for i, dir := range roots {
		if e := os.MkdirAll(filepath.Join(dir, "Folder"), 0755); e != nil {
			t.Fatal(e)
		}
		for _, name := range []string{"Zalo.lnk", "Uninstall Zalo.lnk", "script.cmd", "Visual Studio Code.LNK", "Setup.lnk", "readme.txt", "Photo Studio 1.lnk", "Photo Studio 2.lnk", "Google Drive.lnk", "Google Chrome.lnk", "Windows PowerShell.lnk"} {
			if i == 0 && name != "Zalo.lnk" {
				continue
			}
			if e := os.WriteFile(filepath.Join(dir, "Folder", name), []byte("fixture"), 0644); e != nil {
				t.Fatal(e)
			}
		}
	}
	rows := scanShortcuts(ctx, roots)
	if len(rows) != 7 {
		t.Fatal(rows)
	}
	if v, m := matchShortcut("za lô", rows); m || !strings.HasPrefix(v.path, roots[0]) {
		t.Fatal(v, m)
	}
	if v, m := matchShortcut("VS Code", rows); m || v.name != "Visual Studio Code" {
		t.Fatal(v, m)
	}
	if v, m := matchShortcut("Photo Studio", rows); !m || v.path != "" {
		t.Fatal(v, m)
	}
	if v, m := matchShortcut("Google", rows); m || v.path != "" {
		t.Fatal("unexpected Google Drive", v, m)
	}
	if v, m := matchShortcut("chrome", rows); m || v.name != "Google Chrome" {
		t.Fatal(v, m)
	}
	stop, cancel := context.WithCancel(ctx)
	cancel()
	if len(scanShortcuts(stop, roots)) > 0 {
		t.Error("cancelled scan")
	}
}
func TestDesktopTargetSelection(t *testing.T) {
	root := t.TempDir()
	exe := func(s string) string { return filepath.Join(root, s+".exe") }
	t.Setenv("SystemRoot", filepath.Join(root, "Windows"))
	chat := desktopWindow{8, 7, exe("chrome"), "Tắt tab · ChatAI - Google Chrome", "Chrome_WidgetWin_1"}
	unrelated := desktopWindow{9, 8, exe("zalo"), "Zalo", "Chrome_WidgetWin_1"}
	browser := desktopWindow{10, 9, exe("chrome"), "Ví dụ - Google Chrome", "Chrome_WidgetWin_1"}
	windows := []desktopWindow{chat, unrelated, browser}
	if w, ok := targetWindow(windows, "", "", true); !ok || !sameWindow(w, browser) {
		t.Fatal(w)
	}
	if _, ok := targetWindow(windows[:2], "", "", true); ok {
		t.Error("must not close ChatAI or Electron tab")
	}
	if w, ok := targetWindow(windows, "za lô", "", false); !ok || !sameWindow(w, unrelated) {
		t.Fatal(w)
	}
	if w, ok := targetWindow(windows, "Chrome", browser.path, false); !ok || !sameWindow(w, browser) {
		t.Fatal(w)
	}
	if _, ok := targetWindow(windows, "zal", "", false); ok {
		t.Error("substring close")
	}
	other := browser
	other.path = exe("other/chrome")
	if _, ok := targetWindow(append(windows, other), "chrome", "", false); ok {
		t.Error("ambiguous process")
	}
	for _, name := range []string{"winlogon", "svchost", "dwm", "explorer", "ChatAI", "Windows/System32/protected", "powershell", "cmd"} {
		other.path = exe(name)
		if other.safeApp() {
			t.Error(name)
		}
	}
	other = browser
	other.pid++
	if sameWindow(other, browser) {
		t.Error("reused handle")
	}
}
func TestSpeechGateAndOrigin(t *testing.T) {
	a := &app{s: state{Phase: "ready", Session: "session", ID: "mini"}}
	if w := postVoice(a, "tts", "https://evil.org", "session", nil); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if w := postVoice(a, "tts", base, "stale", nil); w.Code != 409 {
		t.Fatal(w.Code)
	}
	for _, input := range []string{"{}", "{\"text\":\"test\",\"command\":\"other\"}", "{\"text\":\"test\"} {}", "{\"text\":\"" + strings.Repeat("a", 481) + "\"}"} {
		if w := postVoice(a, "tts", base, "session", strings.NewReader(input)); w.Code != 400 {
			t.Fatal(w.Code)
		}
	}
}
func TestSpeechMPEGAndFallback(t *testing.T) {
	phrase := "Đã mở ứng dụng cho bạn."
	audio := append([]byte("ID3"), make([]byte, 150)...)
	calls := 0
	for _, text := range []string{phrase, "mật khẩu của bạn", "https://website.vn/", "Không kết nối", "Âm thanh lỗi"} {
		data, _ := json.Marshal(map[string]string{"text": text})
		req := httptest.NewRequest("POST", "/api/tts", bytes.NewReader(data))
		w := httptest.NewRecorder()
		serveSpeech(w, req, func(ctx context.Context, got string) ([]byte, error) {
			calls++
			if _, ok := ctx.Deadline(); !ok || got != text {
				t.Fatal("missing deadline or text")
			}
			if got == "Không kết nối" {
				return nil, errors.New("offline")
			}
			if got == "Âm thanh lỗi" {
				return []byte("html"), nil
			}
			return audio, nil
		})
		if text == phrase {
			if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), audio) || w.Header().Get("Content-Type") != "audio/mpeg" {
				t.Fatal(w.Code)
			}
		} else if w.Code != 204 {
			t.Fatal(text, w.Code)
		}
	}
	if calls != 3 {
		t.Fatal(calls)
	}
}
func TestSpeechRuntimeManifest(t *testing.T) {
	if e := verifySpeech(context.Background(), filepath.Join("..", "engine", "tts")); e != nil {
		t.Fatal(e)
	}
	if e := verifySpeech(context.Background(), t.TempDir()); e == nil {
		t.Fatal("accepted missing runtime")
	}
}
