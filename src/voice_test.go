package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestQuickWhitelist(t *testing.T) {
	for input, target := range map[string]string{"Mở YouTube.": "youtube", "mở Za lô!": "zalo", "Mở Google Chrome": "chrome", "mở Chrome": "chrome", "mo youtube": "youtube", "mở Zalo": "zalo", "Hãy mở You Tube": "youtube", "Mở Google": "google"} {
		intent, ok := parseQuick(input)
		if !ok || intent.app != target || intent.query != "" {
			t.Fatalf("missed %q: %+v", input, intent)
		}
	}
	for _, input := range []string{"mở file", "mở youtube & x", "mở Zalo.exe", "mở chrome --incognito", "mở http://mau.vn", "hãy giải thích mở YouTube", "mở ứng dụng lạ", "mở YouTube\nmở Chrome", "tìm trên Google", "mở Chrome rồi mở Zalo"} {
		if _, ok := parseQuick(input); ok {
			t.Fatalf("unexpected %q", input)
		}
	}
}
func TestQuickFreeQuery(t *testing.T) {
	q := "Bánh mì & café + C++ #1? = 100% / \"XY\" | 🐱 https://example.org"
	for _, s := range []struct{ prefix, host, key string }{
		{"tìm trên Google ", "www.google.com", "q"},
		{"Tìm kiếm trên YouTube: ", "www.youtube.com", "search_query"},
		{"tìm YouTube ", "www.youtube.com", "search_query"},
		{"tim google ", "www.google.com", "q"},
	} {
		cmd, ok := parseQuick(s.prefix + q)
		u, e := url.Parse(cmd.website())
		if !ok || e != nil || u.Scheme != "https" || u.Host != s.host || u.Fragment != "" || len(u.Query()) != 1 || u.Query().Get(s.key) != q {
			t.Fatal(s, cmd, u)
		}
	}
}
func TestQuickOnlyText(t *testing.T) {
	count := 0
	for _, in := range []string{"{\"text\":\"mở Chrome\",\"app\":\"other\"}", "{\"text\":\"mở máy tính\"}", "{\"text\":\"mở Chrome\"} {}", "{\"text\":\"mở Zalo\"}"} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", base+"/api/quick", strings.NewReader(in))
		quickCommand(w, r, func(c quickIntent) string {
			count++
			if c.app != "zalo" {
				t.Fatal(c)
			}
			return "ok"
		})
	}
	if count != 1 {
		t.Fatal(count)
	}
}
func postVoice(a *app, path, origin, session string, reader io.Reader) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", base+"/api/"+path, reader)
	r.Header.Set("Origin", origin)
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-ChatAI-Session", session)
	r.Header.Set("X-ChatAI-Model", "mini")
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	return w
}
func TestVoiceScope(t *testing.T) {
	a := &app{s: state{Phase: "ready", Session: "test", ID: "mini"}}
	for _, path := range []string{"voice/status", "voice/install", "voice/listen", "quick"} {
		if w := postVoice(a, path, "https://example.com", "test", nil); w.Code != 403 {
			t.Fatal(w.Code)
		}
		if w := postVoice(a, path, base, "stale", nil); w.Code != 409 {
			t.Fatal(w.Code)
		}
	}
	for _, payload := range []string{"{}", "{\"pcm\":\"AA==\"}", "{\"path\":\"c:/test.wav\"}", "{\"pcm\":\"xx=\"}"} {
		if w := postVoice(a, "voice/listen", base, "test", strings.NewReader(payload)); w.Code != 400 {
			t.Fatal(w.Code)
		}
	}
	if w := postVoice(a, "voice/install", base, "test", strings.NewReader("{\"model\":\"other\"}")); w.Code != 400 {
		t.Fatal(w.Code)
	}
}
func TestVoiceSilenceAndWAV(t *testing.T) {
	a := &app{s: state{Phase: "ready", Session: "test", ID: "mini"}}
	pcm := make([]byte, 32000)
	raw, _ := json.Marshal(map[string][]byte{"pcm": pcm})
	w := postVoice(a, "voice/listen", base, "test", bytes.NewReader(raw))
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != "{\"text\":\"\"}" {
		t.Fatal(w.Code, w.Body)
	}
	pcm[1] = 12
	wav := wav16(pcm)
	if string(wav[:4]) != "RIFF" || binary.LittleEndian.Uint32(wav[24:]) != 16000 || len(wav) != 32044 || !bytes.Equal(wav[44:], pcm) {
		t.Fatal("WAV")
	}
}

func TestVoiceRealOptIn(t *testing.T) {
	dir := os.Getenv("CHATAI_TEST_SPEECH")
	if dir == "" {
		t.Skip("Set CHATAI_TEST_SPEECH to an isolated local runtime with input.pcm")
	}
	before := root
	root = dir
	defer func() { root = before }()
	t.Setenv("LD_LIBRARY_PATH", filepath.Join(dir, "engine", "whisper"))
	pcm, err := os.ReadFile(filepath.Join(dir, "input.pcm"))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(map[string][]byte{"pcm": pcm})
	a := &app{s: state{Phase: "ready", Session: "test", ID: "mini"}}
	w := postVoice(a, "voice/listen", base, "test", bytes.NewReader(raw))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Hà Nội") || !strings.Contains(w.Body.String(), "thời tiết") {
		t.Fatal(w.Code, w.Body)
	}
	t.Log("Real local Whisper and Vietnamese audio:", w.Body)
}

func TestWhisperInstallOptIn(t *testing.T) {
	if os.Getenv("CHATAI_TEST_WHISPER_DOWNLOAD") != "1" {
		t.Skip("Opt-in download of Whisper Base Q5 into a disposable directory")
	}
	before := root
	root = t.TempDir()
	defer func() { root = before }()
	a := &app{s: state{Phase: "ready", Session: "test", ID: "mini"}}
	w := postVoice(a, "voice/install", base, "test", strings.NewReader(`{"model":"base"}`))
	if w.Code != 200 || localWhisper().Name != "ggml-base-q5_1.bin" {
		t.Fatal(w.Code, w.Body)
	}
	w = postVoice(a, "voice/status", base, "test", nil)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "ggml-base-q5_1.bin") {
		t.Fatal(w.Code, w.Body)
	}
	t.Log("Base Q5 downloaded, verified, detected in models")
}

func TestSpokenCommandsOptIn(t *testing.T) {
	dir := os.Getenv("CHATAI_TEST_SPEECH")
	if dir == "" {
		t.Skip("Requires Vietnamese spoken command samples, no application is opened")
	}
	before := root
	root = dir
	defer func() { root = before }()
	t.Setenv("LD_LIBRARY_PATH", filepath.Join(dir, "engine", "whisper"))
	a := &app{s: state{Phase: "ready", Session: "test", ID: "mini"}}
	for _, name := range []string{"zalo", "youtube"} {
		pcm, err := os.ReadFile(filepath.Join(dir, name+".pcm"))
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(map[string][]byte{"pcm": pcm})
		w := postVoice(a, "voice/listen", base, "test", bytes.NewReader(raw))
		var r struct{ Text string }
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &r) != nil {
			t.Fatal(w.Body)
		}
		q, ok := parseQuick(r.Text)
		if !ok || q.app != name || q.query != "" {
			t.Errorf("%s: %q", name, r.Text)
			continue
		}
		t.Logf("Whisper → whitelist %s: %q (no launch)", q.app, r.Text)
	}
}
