package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Opt-in Vietnamese audio from the same TTS runtime. Recognition and parsing
// only: this test never starts or closes a browser.
func TestSpokenBrowserOptIn(t *testing.T) {
	dir := os.Getenv("CHATAI_TEST_BROWSER_COMMANDS")
	if !filepath.IsAbs(dir) {
		t.Skip("requires local Whisper and isolated command samples")
	}
	before := root
	root = dir
	defer func() { root = before }()
	t.Setenv("LD_LIBRARY_PATH", filepath.Join(dir, "engine", "whisper"))
	a := &app{s: state{Phase: "ready", Session: "test", ID: "mini"}}
	for _, name := range []string{"web", "tab", "chrome", "page", "full", "msedge"} {
		pcm, e := os.ReadFile(filepath.Join(dir, name+".pcm"))
		if e != nil {
			t.Fatal(e)
		}
		data, _ := json.Marshal(map[string][]byte{"pcm": pcm})
		w := postVoice(a, "voice/listen", base, "test", bytes.NewReader(data))
		var answer struct{ Text string }
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &answer) != nil {
			t.Fatal(w.Body)
		}
		q, ok := parseQuick(answer.Text)
		t.Logf("Whisper Small %s: %q -> %s %s", name, answer.Text, q.app, q.query)
		expected := map[string]string{"web": "tab", "tab": "tab", "chrome": "close", "page": "tab", "full": "browser", "msedge": "close"}
		if !ok || !closeBrowserIntent(q) || q.app != expected[name] || name == "tab" && q.query != "recent" || name == "chrome" && keyName(q.query) != "chrome" || name == "msedge" && keyName(q.query) != "edge" {
			t.Errorf("unrecognized command %s", name)
		}
	}
}
