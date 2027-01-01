package main

import (
	"bufio"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Verify the real streaming proxy sends its first chunk before inference ends,
// and that a browser abort frees the backend for the next question.
func TestChatCancellation(t *testing.T) {
	canceled := make(chan struct{})
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer example" {
			t.Error("missing local authorization")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintln(w, "data: first")
		w.(http.Flusher).Flush()
		select {
		case <-r.Context().Done():
			close(canceled)
		case <-time.After(5 * time.Second):
			t.Error("inference did not stop")
		}
	}))
	defer fixture.Close()
	a := &app{engine: &engine{url: fixture.URL, key: "example"}, s: state{ID: "mini", Phase: "ready"}}
	server := httptest.NewServer(a)
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+"/v1/chat/completions", strings.NewReader("{\"messages\":[{\"role\":\"user\",\"content\":\"hello\"}]}"))
	if err != nil {
		t.Fatal(err)
	}
	req.Host = addr
	req.Header.Set("Origin", base)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-ChatAI-Model", "mini")
	response, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	line, err := bufio.NewReader(response.Body).ReadString('\n')
	if err != nil || line != "data: first\n" {
		t.Fatalf("%d %q %v", response.StatusCode, line, err)
	}
	cancel()
	select {
	case <-canceled:
	case <-time.After(3 * time.Second):
		t.Fatal("browser cancellation did not propagate")
	}
}

func TestChatModelChanged(t *testing.T) {
	a := &app{s: state{ID: "pro", Phase: "ready"}}
	r := httptest.NewRequest(http.MethodPost, base+"/v1/chat/completions", nil)
	r.Header.Set("X-ChatAI-Model", "mini")
	w := httptest.NewRecorder()
	a.chat(w, r)
	if w.Code != http.StatusConflict {
		t.Fatal(w.Code)
	}
}

func TestCurrentAssets(t *testing.T) {
	prev := root
	root = ".."
	defer func() { root = prev }()
	a := &app{s: state{ID: "mini", Phase: "ready"}}
	for _, file := range []string{"chatai.html", "theme.css", "appearance.js", "desktop.js", "plus.js", "app.js", "local.js", "documents-worker.js", "code-worker.js", "pdf.worker.min.mjs", "plus.css"} {
		r := httptest.NewRequest(http.MethodGet, base+"/"+file, nil)
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != 200 || w.Body.Len() == 0 {
			t.Fatalf("%s status %d", file, w.Code)
		}
		if strings.HasSuffix(file, "js") && !strings.HasPrefix(w.Header().Get("Content-Type"), "text/javascript") && !strings.HasPrefix(w.Header().Get("Content-Type"), "application/javascript") {
			t.Error(file)
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Error("stale asset risk", file)
		}
	}
}
