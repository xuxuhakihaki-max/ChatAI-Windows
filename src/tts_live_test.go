package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Explicit only. One synthetic phrase, no recordings or conversation state.
func TestReadoutLiveOptIn(t *testing.T) {
	if os.Getenv("CHATAI_TTS_LIVE") != "1" {
		t.Skip("requires Microsoft speech connectivity")
	}
	prev := root
	defer func() { root = prev }()
	root, _ = filepath.Abs("..")
	reader := edgeAudio
	if runtime.GOOS != "windows" {
		reader = func(ctx context.Context, text string) ([]byte, error) {
			cmd := exec.CommandContext(ctx, "python", "-B", "-c", speechScript)
			cmd.Stdin = strings.NewReader(text)
			return cmd.Output()
		}
	}
	data, _ := json.Marshal(map[string]string{"text": "Đã mở ứng dụng cho bạn."})
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/api/tts", strings.NewReader(string(data)))
	serveSpeech(w, r, reader)
	if w.Code != 200 || w.Body.Len() < 1000 {
		t.Fatalf("no MPEG, HTTP status %d", w.Code)
	}
	t.Logf("%s %s audio via HoaiMyNeural, %d bytes", runtime.GOOS, w.Header().Get("Content-Type"), w.Body.Len())
}
