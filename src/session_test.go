package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// A tab may show the same model ID after a different launch. A stop from
// that tab must not kill the replacement process.
func TestStopLaunchGuard(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	session := token()
	a := &app{s: state{Phase: "ready", ID: "mini", Session: session}, cancel: cancel, stopped: make(chan struct{})}
	go func() { <-ctx.Done(); a.finish(ctx, nil) }()
	sendStop := func(id string) int {
		req := httptest.NewRequest("POST", base+"/api/stop", strings.NewReader("{}"))
		req.Header.Set("Origin", base)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-ChatAI-Session", id)
		out := httptest.NewRecorder()
		a.ServeHTTP(out, req)
		return out.Code
	}
	if got := sendStop(token()); got != http.StatusConflict || ctx.Err() != nil {
		t.Fatalf("stale request: %d / %v", got, ctx.Err())
	}
	status := checkHTTP(a, "/api/status", "")
	if !strings.Contains(status.Body.String(), session) {
		t.Fatal("missing identifier")
	}
	if got := sendStop(session); got != 200 {
		t.Fatalf("current session: %d", got)
	}
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("not stopped")
	}
	if strings.Contains(checkHTTP(a, "/api/status", "").Body.String(), session) {
		t.Fatal("retained old launch ID")
	}
	if got := sendStop(session); got != http.StatusConflict {
		t.Fatalf("replayed request: %d", got)
	}
}

// The model name can be the same after a new launch. A stale browser tab
// must not enqueue a request or any of its documents in that new session.
func TestChatLaunchGuard(t *testing.T) {
	hits := make(chan struct{}, 2)
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits <- struct{}{}
		w.WriteHeader(200)
	}))
	defer backend.Close()
	a := &app{s: state{Phase: "ready", ID: "mini", Session: token()}, engine: &engine{url: backend.URL}}
	send := func(session string) int {
		req := httptest.NewRequest("POST", base+"/v1/chat/completions", strings.NewReader(`{"messages":[{"role":"user","content":"test"}]}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", base)
		req.Header.Set("X-ChatAI-Model", "mini")
		req.Header.Set("X-ChatAI-Session", session)
		out := httptest.NewRecorder()
		a.ServeHTTP(out, req)
		return out.Code
	}
	if code := send(token()); code != 409 || len(hits) != 0 {
		t.Fatalf("stale tab returned %d, requests reaching model %d", code, len(hits))
	}
	if code := send(a.s.Session); code != 200 || len(hits) != 1 {
		t.Fatalf("current tab returned %d, requests reaching model %d", code, len(hits))
	}
}
