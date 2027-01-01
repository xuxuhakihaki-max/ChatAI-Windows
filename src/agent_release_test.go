package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestAgentClassifierFailureNeverPromotesArmedQuick(t *testing.T) {
	c, b, d := demoAgent()
	b.intent = "error"
	if !c.run(t.Context(), "bật Agent", 0, "").Handled || !c.snapshot(false).Armed {
		t.Fatal("not armed")
	}
	r := c.run(t.Context(), "đóng Chrome", 0, "")
	if r.Quick || !r.Handled || r.Permit != "" || c.snapshot(false).Armed || len(d.events) != 0 {
		t.Fatal(r)
	}
}

func TestAgentQuickPermitAtomicAndRevocable(t *testing.T) {
	c, b, _ := demoAgent()
	const cmd = "đóng tab"
	try := func(text, key string, want int) {
		t.Helper()
		body, _ := json.Marshal(map[string]string{"text": text, "permit": key})
		r := httptest.NewRequest(http.MethodPost, base+"/api/quick", strings.NewReader(string(body)))
		w := httptest.NewRecorder()
		quickWithAgent(w, r, c, func(context.Context, quickIntent) string { t.Fatal("dispatched invalid command"); return "" })
		if w.Code != want {
			t.Fatal(w.Code, w.Body)
		}
	}
	key := c.run(t.Context(), cmd, 0, "").Permit
	if key == "" {
		t.Fatal("no permit")
	}
	try(cmd, "", 409)
	try("đóng Chrome", key, 409)
	c.stop("Stop")
	try(cmd, key, 409)
	key = c.run(t.Context(), cmd, 1, "").Permit
	ctx, release, ok := c.claimQuick(t.Context(), key, cmd)
	if !ok {
		t.Fatal("grant denied")
	}
	if !c.run(t.Context(), "hỏi", 1, "").Handled || b.classes != 0 {
		t.Fatal("overlap")
	}
	c.stop("Dừng")
	if ctx.Err() == nil {
		t.Fatal("quick command did not receive stop")
	}
	release()
	try(cmd, key, 409)
	key = c.run(t.Context(), cmd, 2, "").Permit
	c.mu.Lock()
	c.quickUntil = time.Now().Add(-time.Second)
	c.mu.Unlock()
	try(cmd, key, 409)
}

func TestAgentQuickPermitSingleUse(t *testing.T) {
	c, _, _ := demoAgent()
	const cmd = "mở Zalo"
	key := c.run(t.Context(), cmd, 0, "").Permit
	ctx, release, ok := c.claimQuick(t.Context(), key, cmd)
	if !ok || ctx.Err() != nil {
		t.Fatal("rejected")
	}
	release()
	if _, _, ok = c.claimQuick(t.Context(), key, cmd); ok {
		t.Fatal("replayed")
	}
	key = c.run(t.Context(), cmd, 0, "").Permit
	if requestAgent(t, c, "settings", `{"On":true,"Model":"Auto"}`, false).Code != 200 {
		t.Fatal("switch")
	}
	if _, _, ok = c.claimQuick(t.Context(), key, cmd); ok {
		t.Fatal("stale after switch")
	}
}

func TestAgentPolicyRejectsHiddenDirectionChanges(t *testing.T) {
	for _, a := range []agentAction{{Tool: "system_shell", Action: "recycle", Target: "report\u202egnp.exe"}, {Tool: "input_control", Action: "type", Text: "a\u2067b"}} {
		if _, err := a.policy(screen{win: desktopWindow{handle: 7}, W: 10, H: 10}); err == nil {
			t.Fatal("disguised action")
		}
	}
}

func TestAgentShutdownCancelsVisionAndWaitsForRelease(t *testing.T) {
	vision, draining, allowExit := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var psCount, unloads atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/ps" {
			if r.Method != http.MethodGet {
				t.Error("wrong method")
			}
			switch psCount.Add(1) {
			case 1:
				send(w, map[string]any{"models": []string{}})
			case 2:
				close(draining)
				send(w, map[string]any{"models": []any{map[string]string{"name": "library/" + agentVision}}})
			default:
				select {
				case <-allowExit:
				case <-r.Context().Done():
					return
				}
				send(w, map[string]any{"models": []any{map[string]string{"model": "other:latest"}}})
			}
			return
		}
		var body map[string]any
		if json.NewDecoder(r.Body).Decode(&body) != nil {
			t.Error("invalid POST")
			return
		}
		switch r.URL.Path {
		case "/api/chat":
			if body["model"] == agentDefault {
				send(w, map[string]any{"done": true, "message": map[string]string{"content": `{"intent":"AGENT_ON"}`}})
				return
			}
			if body["model"] != agentVision || psCount.Load() != 1 {
				t.Error("switched before confirmed unload")
			}
			close(vision)
			select {
			case <-r.Context().Done():
			case <-time.After(4 * time.Second):
				t.Error("planner still running")
			}
		case "/api/generate":
			idx := unloads.Add(1)
			if (idx == 1 && body["model"] != agentDefault) || (idx == 2 && body["model"] != agentVision) || body["keep_alive"] != float64(0) || body["stream"] != false {
				t.Error(body)
			}
			send(w, map[string]any{"done": true, "done_reason": "unload"})
		default:
			t.Error("unexpected route")
		}
	}))
	defer srv.Close()
	o := newOllamaAgent()
	o.endpoint = srv.URL
	o.free = func(context.Context) int { return 5000 }
	d := &demoDesktop{}
	c := newAgent(o, d)
	done := make(chan agentReply, 1)
	go func() { done <- c.run(t.Context(), "Thực hiện giúp tôi", 0, agentVision) }()
	select {
	case <-vision:
	case <-time.After(3 * time.Second):
		t.Fatal("vision never started")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	closing := make(chan error, 1)
	go func() { closing <- c.shutdown(ctx) }()
	select {
	case <-draining:
	case <-ctx.Done():
		t.Fatal("no unload")
	}
	if s := c.snapshot(false); !s.Busy || s.Enabled || s.Confirm != nil || s.Armed {
		t.Error(s)
	}
	select {
	case <-closing:
		t.Error("early shutdown")
	default:
	}
	close(allowExit)
	select {
	case err := <-closing:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("shutdown did not complete")
	}
	<-done
	if o.loaded != "" || o.layers != 0 || o.retiring || psCount.Load() != 3 || unloads.Load() != 2 || len(d.events) > 0 || c.snapshot(false).Busy {
		t.Fatal("leaked ownership or action")
	}
	if c.run(t.Context(), "đóng tab", c.snapshot(false).Epoch, "").Quick {
		t.Fatal("accepted after shutdown")
	}
}

func TestAgentRefusesReuseAfterUnverifiedRelease(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/generate":
			send(w, map[string]any{"done": true, "done_reason": "unload"})
		case "/api/ps":
			send(w, map[string]any{"models": nil})
		default:
			calls.Add(1)
			http.Error(w, "unexpected", 500)
		}
	}))
	defer srv.Close()
	o := newOllamaAgent()
	o.endpoint = srv.URL
	o.loaded = agentDefault
	if o.Release() == nil || !o.retiring {
		t.Fatal("unverified release passed")
	}
	for _, name := range []string{agentDefault, agentVision} {
		if _, err := o.Next(t.Context(), name, "x", "", screen{}); err == nil || calls.Load() != 0 || o.loaded != agentDefault {
			t.Fatal("unverified model reused")
		}
	}
}

func TestAgentRejectExpiredApprovalEvenBeforeTimerDelivery(t *testing.T) {
	c, _, d := demoAgent(agentAction{Tool: "system_shell", Action: "restart"})
	done := runJob(c)
	p := awaitChallenge(t, c)
	c.mu.Lock()
	expired := *p
	expired.expires = time.Now().Add(-time.Millisecond)
	c.state.Confirm = &expired
	c.mu.Unlock()
	if c.approve(p.ID, true) {
		t.Fatal("expired confirmation accepted")
	}
	c.stop("Dừng")
	<-done
	if len(d.events) != 0 {
		t.Fatal("expired action executed")
	}
}
