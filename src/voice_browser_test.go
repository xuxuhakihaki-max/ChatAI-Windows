package main

import (
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Optional isolated Linux integration run using real static files, loopback
// origin checks and speech recognition. No production data or real microphone.
func TestVoiceBrowserOptIn(t *testing.T) {
	dir := os.Getenv("CHATAI_TEST_BROWSER_SPEECH")
	if dir == "" {
		t.Skip("Set CHATAI_TEST_BROWSER_SPEECH to an isolated runtime")
	}
	before := root
	root = dir
	defer func() { root = before }()
	t.Setenv("LD_LIBRARY_PATH", filepath.Join(dir, "engine", "whisper"))
	ln, err := net.Listen("tcp4", addr)
	if err != nil {
		t.Fatal(err)
	}
	a := &app{s: state{Phase: "ready", ID: "mini", Device: "CPU", Session: "synthetic-voice-test"}}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" && r.URL.Path != "/api/voice/status" && r.URL.Path != "/api/voice/listen" {
			http.Error(w, "test endpoint disabled", 403)
			return
		}
		a.ServeHTTP(w, r)
	})
	server := &http.Server{Handler: handler, ReadHeaderTimeout: time.Second * 5}
	go server.Serve(ln)
	defer server.Close()
	output, err := exec.Command("python", "../dev/work/core125/voice_browser.py", filepath.Join(dir, "input.pcm")).CombinedOutput()
	t.Log(string(output))
	if err != nil {
		t.Fatal(err)
	}
}
