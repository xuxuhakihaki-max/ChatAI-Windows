package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type demoBrain struct {
	intent                         string
	actions                        []agentAction
	calls, fail, releases, classes int
	think                          func(context.Context, string) (agentAction, error)
}

func (b *demoBrain) Classify(_ context.Context, goal string) (string, error) {
	b.classes++
	if b.intent == "error" {
		return "", errors.New("offline")
	}
	return b.intent, nil
}
func (b *demoBrain) Next(ctx context.Context, model, goal, history string, s screen) (agentAction, error) {
	b.calls++
	if b.think != nil {
		return b.think(ctx, goal)
	}
	if b.calls <= b.fail {
		return agentAction{}, errors.New("phản hồi không đầy đủ")
	}
	idx := b.calls - 1 - b.fail
	if idx >= len(b.actions) {
		return agentAction{Tool: "finish", Text: "Đã xong."}, nil
	}
	return b.actions[idx], nil
}
func (b *demoBrain) Release() error { b.releases++; return nil }

type demoDesktop struct {
	events      []agentAction
	reads, fail int
	fixed       bool
	execute     func(context.Context, agentAction, screen) (string, error)
}

func (d *demoDesktop) Inspect(ctx context.Context) (screen, error) {
	d.reads++
	if d.reads <= d.fail {
		return screen{}, errors.New("đang tải")
	}
	i := len(d.events)
	if d.fixed {
		i = 0
	}
	title := fmt.Sprintf("Cửa sổ %d", i)
	return screen{win: desktopWindow{handle: 11, pid: 7, path: "chrome.exe", title: title, class: "Chrome_WidgetWin_1"}, Title: title, W: 960, H: 540, Tree: "Button"}, nil
}
func (d *demoDesktop) Execute(ctx context.Context, a agentAction, s screen) (string, error) {
	if d.execute != nil {
		return d.execute(ctx, a, s)
	}
	d.events = append(d.events, a)
	return "Đã thực hiện.", nil
}
func demoAgent(actions ...agentAction) (*agentController, *demoBrain, *demoDesktop) {
	b := &demoBrain{intent: agentOn, actions: actions}
	d := &demoDesktop{}
	c := newAgent(b, d)
	c.wait = time.Millisecond
	c.deadline = time.Second
	return c, b, d
}
func issueAgent(c *agentController) agentReply {
	return c.run(context.Background(), "Bạn giúp thao tác trên máy với.", 0, "Auto")
}
func runJob(c *agentController) <-chan agentReply {
	done := make(chan agentReply, 1)
	go func() { done <- issueAgent(c) }()
	return done
}
func awaitChallenge(t *testing.T, c *agentController) *challenge {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if p := c.snapshot(false).Confirm; p != nil {
			return p
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("no challenge: %+v", c.snapshot(false))
	return nil
}
func TestAgentDefaultAndIntentRouting(t *testing.T) {
	for _, k := range []string{chatOnly, agentOn, agentOff, "unknown", "error"} {
		c, b, d := demoAgent(agentAction{Tool: "ui_inspect", Action: "inspect"})
		if s := c.snapshot(false); s.Enabled || s.Armed || s.Model != "Auto" {
			t.Fatal(s)
		}
		b.intent = k
		r := c.run(t.Context(), "Bạn nghĩ sao về việc này?", 0, "")
		if (k == agentOn) != (d.reads == 1) || b.classes != 1 || len(d.events) != 0 || b.releases != 1 {
			t.Fatal(k, r)
		}
		if k == agentOff && r.Intent != agentOff {
			t.Fatal(r)
		}
		if s := c.snapshot(false); s.Enabled || s.Armed || s.Busy {
			t.Fatal(s)
		}
		if k == chatOnly && r.Handled {
			t.Fatal("must return to chat")
		}
	}
}
func TestAgentFastCommandsAndManualSwitch(t *testing.T) {
	c, b, d := demoAgent()
	for _, s := range []string{"đóng tab vừa mở", "tắt hẳn trình duyệt", "mở YouTube", "đóng Microsoft Edge", "mở Zalo", "phát học Python trên YouTube"} {
		if !c.run(t.Context(), s, 0, "").Quick {
			t.Error(s)
		}
	}
	if b.classes != 0 || d.reads != 0 {
		t.Fatal("legacy commands must remain independent")
	}
	if singleQuick("mở Zalo rồi gửi tin") || singleQuick("tắt Agent") {
		t.Fatal("compound command")
	}
	if r := c.run(t.Context(), "bật Agent", 0, ""); !r.Handled || !c.snapshot(false).Armed {
		t.Fatal(r)
	}
	b.intent = chatOnly
	if issueAgent(c).Handled || c.snapshot(false).Armed {
		t.Fatal("chat did not disarm")
	}
}
func TestAgentReactFourTools(t *testing.T) {
	c, b, d := demoAgent(agentAction{Tool: "window_system", Action: "open", Target: "Chrome"}, agentAction{Tool: "ui_inspect", Action: "inspect"}, agentAction{Tool: "input_control", Action: "scroll", Target: "down"}, agentAction{Tool: "system_shell", Action: "ps_date"})
	r := issueAgent(c)
	s := c.snapshot(false)
	if r.Text != "Đã xong." || len(s.Log) != 4 || len(d.events) != 3 || d.reads != 4 || b.calls != 5 {
		t.Fatal(r, s, d)
	}
	for i, l := range s.Log {
		if !l.OK || l.Step != i+1 || l.Tool != b.actions[i].Tool || l.Target == "" || l.Result == "" {
			t.Fatal(l)
		}
	}
}
func TestAgentMaxSteps(t *testing.T) {
	c, b, d := demoAgent()
	for i := 0; i < 21; i++ {
		b.actions = append(b.actions, agentAction{Tool: "system_shell", Action: []string{"ps_date", "cmd_version"}[i%2]})
	}
	r := issueAgent(c)
	if b.calls != 15 || len(d.events) != 15 || !strings.Contains(r.Text, "15") {
		t.Fatal(r, b.calls, len(d.events))
	}
}
func TestAgentNoChangeNoDoubleExecution(t *testing.T) {
	c, _, d := demoAgent(agentAction{Tool: "window_system", Action: "open", Target: "Zalo"})
	d.fixed = true
	if r := issueAgent(c); len(d.events) != 1 || d.reads != 4 || !strings.Contains(r.Text, "không thay đổi") {
		t.Fatal(r, d)
	}
}
func TestAgentBoundedRetries(t *testing.T) {
	for _, n := range []int{2, 3, 7} {
		c, b, d := demoAgent(agentAction{Tool: "ui_inspect", Action: "inspect"})
		b.fail = n
		r := issueAgent(c)
		if n == 2 && r.Text != "Đã xong." || n >= 3 && (b.calls != 3 || d.reads != 0) {
			t.Fatal(n, r, b.calls)
		}
		c, _, d = demoAgent(agentAction{Tool: "ui_inspect", Action: "inspect"})
		d.fail = n
		issueAgent(c)
		if d.reads != 3 {
			t.Fatal(d.reads)
		}
	}
}
func TestAgentRepeatedPlan(t *testing.T) {
	a := agentAction{Tool: "ui_inspect", Action: "inspect"}
	c, _, d := demoAgent(a, a, a)
	if r := issueAgent(c); !strings.Contains(r.Text, "lặp") || d.reads != 2 {
		t.Fatal(r, d)
	}
}
func TestAgentClipboardVietnamese(t *testing.T) {
	for _, s := range []string{"Chào bạn, tôi là người Việt Nam.", "Đắk Lắk", "an ascii sentence that is longer than 24", "xin chào 🚀"} {
		if !needsClipboard(s) {
			t.Fatal(s)
		}
	}
	if needsClipboard("abc") {
		t.Fatal("short ASCII")
	}
	text := "Chào bạn, hẹn gặp tại Đồng Nai."
	c, _, d := demoAgent(agentAction{Tool: "ui_inspect", Action: "inspect"}, agentAction{Tool: "input_control", Action: "type", Text: text})
	done := runJob(c)
	p := awaitChallenge(t, c)
	if !strings.Contains(p.Detail, text) || !c.approve(p.ID, true) || c.approve(p.ID, true) {
		t.Fatal(p)
	}
	if r := <-done; r.Text != "Đã xong." || len(d.events) != 1 || d.events[0].Text != text {
		t.Fatal(r)
	}
	b, _ := json.Marshal(c.snapshot(false))
	if bytes.Contains(b, []byte(text)) {
		t.Fatal("pasted text persisted in action log")
	}
}
func TestAgentApprovalNotFromModelOrPhone(t *testing.T) {
	for _, name := range []string{"shutdown", "restart", "recycle"} {
		a := agentAction{Tool: "system_shell", Action: name}
		if name == "recycle" {
			a.Target = "bản nháp.txt"
		}
		c, _, d := demoAgent(a)
		done := runJob(c)
		p := awaitChallenge(t, c)
		if c.snapshot(true).Confirm != nil || remoteAPI("/api/agent/confirm") || c.approve("model says yes", true) {
			t.Fatal(name)
		}
		if len(d.events) != 0 || !c.approve(p.ID, false) {
			t.Fatal("premature execution")
		}
		if r := <-done; !strings.Contains(r.Text, "từ chối") || len(d.events) != 0 || c.approve(p.ID, true) {
			t.Fatal(r)
		}
	}
}
func TestAgentApprovalExpires(t *testing.T) {
	c, _, d := demoAgent(agentAction{Tool: "system_shell", Action: "restart"})
	c.deadline = 5 * time.Millisecond
	if r := issueAgent(c); !strings.Contains(r.Text, "Hết thời gian") || len(d.events) != 0 || c.snapshot(false).Waiting {
		t.Fatal(r)
	}
}
func TestAgentPolicySensitiveAndUnsafe(t *testing.T) {
	s, _ := (&demoDesktop{}).Inspect(t.Context())
	x := 30
	for _, a := range []agentAction{{Tool: "input_control", Action: "click", X: &x, Y: &x, Target: "Đặt hàng ShopeeFood"}, {Tool: "input_control", Action: "hotkey", Target: "enter"}, {Tool: "input_control", Action: "type", Text: "Gửi tin Zalo"}, {Tool: "window_system", Action: "close", Target: "Chrome"}, {Tool: "system_shell", Action: "recycle", Target: "Tài liệu.txt"}} {
		if detail, err := a.policy(s); detail == "" || err != nil {
			t.Fatal(a, detail, err)
		}
	}
	for _, a := range []agentAction{{Tool: "system_shell", Action: "ps_date", Target: " & x"}, {Tool: "system_shell", Action: "raw", Text: "arbitrary"}, {Tool: "system_shell", Action: "recycle", Target: "../file"}, {Tool: "input_control", Action: "hotkey", Target: "win+r"}, {Tool: "input_control", Action: "click", Target: "pay"}, {Tool: "window_system", Action: "open", Target: "cmd"}, {Tool: "allow"}, {Tool: "window_system", Action: "open", Target: "file://foo"}} {
		if _, err := a.policy(s); err == nil {
			t.Fatal(a)
		}
	}
	s.Password = true
	if _, err := (agentAction{Tool: "input_control", Action: "type", Text: "x"}).policy(s); err == nil {
		t.Fatal("password")
	}
}
func TestAgentKillWhilePlanning(t *testing.T) {
	for _, method := range []string{"Esc", "button", "voice", "off", "disconnect"} {
		c, b, d := demoAgent()
		started := make(chan struct{})
		b.think = func(ctx context.Context, _ string) (agentAction, error) {
			close(started)
			<-ctx.Done()
			return agentAction{Tool: "system_shell", Action: "ps_date"}, nil
		}
		parent, cancel := context.WithCancel(t.Context())
		end := make(chan agentReply, 1)
		go func() { end <- c.run(parent, "Bạn giúp tôi với", 0, "Auto") }()
		<-started
		switch method {
		case "voice":
			if !c.voiceStop("Dừng lại!") {
				t.Fatal(method)
			}
		case "off":
			c.run(t.Context(), "không cần nữa", 0, "")
		case "disconnect":
			cancel()
		case "button":
			requestAgent(t, c, "stop", "{}", false)
		default:
			c.stop("Đã dừng bằng Esc.")
		}
		select {
		case <-end:
		case <-time.After(time.Second):
			t.Fatal("stop stalled")
		}
		cancel()
		if c.snapshot(false).Enabled || len(d.events) != 0 || b.releases != 1 {
			t.Fatal(method)
		}
	}
}
func TestAgentVoiceStopWords(t *testing.T) {
	for _, v := range []string{"Dừng lại.", "dừng", "thôi!", "Hủy", "huỷ", "STOP!", "Bạn ơi, dừng ngay.", "Hãy dừng lại nhé."} {
		if !voiceStopText(v) {
			t.Fatal(v)
		}
	}
	if voiceStopText("hướng dẫn sử dụng Windows") || voiceStopText("stopping") {
		t.Fatal("false positive")
	}
}
func TestAgentStopRevokesPendingApproval(t *testing.T) {
	c, _, d := demoAgent(agentAction{Tool: "system_shell", Action: "shutdown"})
	done := runJob(c)
	p := awaitChallenge(t, c)
	c.stop("stop")
	if c.approve(p.ID, true) {
		t.Fatal("stale approval")
	}
	<-done
	if len(d.events) > 0 || c.snapshot(false).Enabled {
		t.Fatal("action after stop")
	}
	if r := issueAgent(c); !strings.Contains(r.Text, "quyền đã đổi") {
		t.Fatal(r)
	}
}
func TestAgentCancelDuringExecution(t *testing.T) {
	c, _, d := demoAgent(agentAction{Tool: "system_shell", Action: "ps_date"})
	started := make(chan struct{})
	var runs atomic.Int32
	d.execute = func(ctx context.Context, _ agentAction, _ screen) (string, error) {
		runs.Add(1)
		close(started)
		<-ctx.Done()
		return "", ctx.Err()
	}
	done := runJob(c)
	<-started
	if !strings.Contains(issueAgent(c).Text, "lệnh khác") {
		t.Fatal("overlap")
	}
	c.stop("stop")
	<-done
	if runs.Load() != 1 {
		t.Fatal("replayed")
	}
}
func requestAgent(t *testing.T, c *agentController, route, data string, phone bool) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", base+"/api/agent/"+route, strings.NewReader(data))
	c.api(w, r, phone)
	return w
}
func TestAgentHTTPGate(t *testing.T) {
	c, _, _ := demoAgent()
	app := &app{agent: c, s: state{Phase: "ready", ID: "mini", Session: "s"}}
	for _, session := range []string{"", "stale", "s"} {
		r := httptest.NewRequest("POST", base+"/api/agent/state", strings.NewReader("{}"))
		r.Header.Set("Origin", base)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-ChatAI-Session", session)
		r.Header.Set("X-ChatAI-Model", "mini")
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		if (session == "s") != (w.Code == 200) {
			t.Fatal(w.Code, w.Body)
		}
	}
	if requestAgent(t, c, "run", `{"Text":"ok","tool":"system_shell"}`, false).Code != 400 {
		t.Fatal("raw tool")
	}
	if requestAgent(t, c, "confirm", `{"ID":"x","Approve":true}`, true).Code != 403 {
		t.Fatal("remote confirmation")
	}
	if !remoteAPI("/api/agent/stop") || remoteAPI("/api/agent/execute") {
		t.Fatal("allowed routes")
	}
	if requestAgent(t, c, "settings", `{"On":true,"Model":"qwen3:14b"}`, false).Code != 200 || !c.snapshot(false).Armed {
		t.Fatal("switch")
	}
	if requestAgent(t, c, "settings", `{"Epoch":1,"On":true,"Model":"bogus"}`, false).Code != 409 {
		t.Fatal("unknown model")
	}
}
func TestAgentBudget(t *testing.T) {
	for m := range agentModels {
		n, zero := agentBudget(m, 0)
		_, low := agentBudget(m, 3100)
		_, high := agentBudget(m, 12288)
		if n > 3072 || m == "qwen3:14b" && n > 2048 || zero != 0 || low >= high || high > 40 {
			t.Fatal(m, n, zero, low, high)
		}
	}
}
func TestAgentOllamaSwitchAndVision(t *testing.T) {
	var mu sync.Mutex
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model    string
			Keep     any `json:"keep_alive"`
			Options  map[string]int
			Messages []struct{ Images [][]byte }
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			t.Error("bad request")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if r.URL.Path == "/api/generate" {
			if req.Keep != float64(0) {
				t.Error("missing numeric keep_alive 0", req.Keep)
			}
			calls = append(calls, "-"+req.Model)
			send(w, map[string]any{"done": true, "done_reason": "unload"})
			return
		}
		calls = append(calls, req.Model)
		if req.Options["num_ctx"] > 3072 || len(req.Messages) != 2 {
			t.Error(req.Options)
		}
		out := `{"tool":"finish","text":"x"}`
		if len(calls) == 1 {
			out = `{"intent":"AGENT_ON"}`
		}
		if req.Model == agentVision {
			data := req.Messages[1].Images
			if len(data) != 1 || len(data[0]) > 256<<10 {
				t.Error("vision image")
			}
			out = "Button"
		} else if len(req.Messages[1].Images) > 0 {
			t.Error("image sent to text model")
		}
		send(w, map[string]any{"done": true, "message": map[string]string{"content": out}})
	}))
	defer srv.Close()
	o := &ollamaAgent{endpoint: srv.URL, free: func(context.Context) int { return 8000 }}
	if k, err := o.Classify(t.Context(), "Nhờ bạn làm giúp"); k != agentOn || err != nil {
		t.Fatal(k, err)
	}
	var jpg bytes.Buffer
	jpeg.Encode(&jpg, image.NewRGBA(image.Rect(0, 0, 240, 180)), nil)
	if _, err := o.Next(t.Context(), "Auto", "read", "", screen{JPEG: jpg.Bytes(), W: 240, H: 180}); err != nil {
		t.Fatal(err)
	}
	for _, m := range []string{"qwen3:14b", "qwen2.5-coder:7b"} {
		if _, err := o.Next(t.Context(), m, "test", "", screen{}); err != nil {
			t.Fatal(err)
		}
	}
	if o.Release() != nil {
		t.Fatal("unload")
	}
	mu.Lock()
	defer mu.Unlock()
	if strings.Join(calls, ",") != "qwen3:8b,-qwen3:8b,minicpm-v:latest,-minicpm-v:latest,qwen3:8b,-qwen3:8b,qwen3:14b,-qwen3:14b,qwen2.5-coder:7b,-qwen2.5-coder:7b" {
		t.Fatal(calls)
	}
}
func TestAgentUnloadFailureBlocksSwap(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/generate" {
			t.Error("overlapping allocation")
		}
		http.Error(w, "busy", 503)
	}))
	defer srv.Close()
	o := &ollamaAgent{loaded: agentDefault, endpoint: srv.URL}
	if _, err := o.Next(t.Context(), agentVision, "x", "", screen{}); err == nil || o.loaded != agentDefault {
		t.Fatal("swapped despite unload failure")
	}
}
func TestAgentVoiceRealOptIn(t *testing.T) {
	dir := os.Getenv("CHATAI_TEST_AGENT_SPEECH")
	if !filepath.IsAbs(dir) {
		t.Skip("Vietnamese speech fixtures")
	}
	before := root
	root = dir
	defer func() { root = before }()
	t.Setenv("LD_LIBRARY_PATH", filepath.Join(dir, "engine", "whisper"))
	for _, k := range []string{"stop", "halt", "stopvn", "stopnow", "stopenglish"} {
		b, err := os.ReadFile(filepath.Join(dir, k+".pcm"))
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(map[string]any{"pcm": b, "watch": true})
		c, _, _ := demoAgent()
		c.state.Enabled = true
		a := &app{agent: c, s: state{Phase: "ready", Session: "test", ID: "mini"}}
		r := postVoice(a, "voice/listen", base, "test", bytes.NewReader(raw))
		t.Log(k, r.Body.String())
		if r.Code != 200 || c.snapshot(false).Enabled || !strings.Contains(r.Body.String(), "stopped") {
			t.Errorf("missed %s", k)
		}
	}
}

func TestAgentLocalBootstrapAndPermissions(t *testing.T) {
	c, _, _ := demoAgent()
	a := &app{agent: c, s: state{Phase: "ready", Session: "s", ID: "mini"}}
	w := httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest("GET", base+"/local.js", nil))
	if !strings.Contains(w.Result().Header.Get("Content-Type"), "javascript") || !strings.Contains(w.Body.String(), "ChatAIAgent=true") || !strings.Contains(w.Body.String(), "ChatAIState") {
		t.Fatal(w.Result().Header)
	}
	for _, origin := range []string{"", "https://example.org"} {
		w = httptest.NewRecorder()
		r := httptest.NewRequest("POST", base+"/api/agent/run", strings.NewReader(`{"Text":"mở máy"}`))
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-ChatAI-Session", "s")
		r.Header.Set("X-ChatAI-Model", "mini")
		a.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatal("invalid origin", origin)
		}
	}
}

func TestAgentUntrustedModelCannotApprove(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		send(w, map[string]any{"done": true, "message": map[string]string{"content": `{"tool":"system_shell","action":"restart","approved":true}`}})
	}))
	defer srv.Close()
	o := &ollamaAgent{endpoint: srv.URL, free: func(context.Context) int { return 0 }}
	if _, err := o.Next(t.Context(), "Auto", "x", "", screen{}); err == nil {
		t.Fatal("model provided its own approval")
	}
}
func TestAgentStopDuringOllamaRequest(t *testing.T) {
	started, unload := make(chan struct{}), make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if r.URL.Path == "/api/generate" {
			if body["model"] != agentDefault || body["keep_alive"] != float64(0) {
				t.Error(body)
			}
			unload <- struct{}{}
			send(w, map[string]any{"done": true, "done_reason": "unload"})
			return
		}
		close(started)
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
			t.Error("Ollama not cancelled")
		}
	}))
	defer srv.Close()
	c := newAgent(&ollamaAgent{endpoint: srv.URL, free: func(context.Context) int { return 7000 }}, &demoDesktop{})
	done := runJob(c)
	<-started
	c.stop("Dừng")
	select {
	case <-unload:
	case <-time.After(2 * time.Second):
		t.Fatal("no unload request")
	}
	<-done
	if s := c.snapshot(false); s.Enabled || s.Busy {
		t.Fatal(s)
	}
}
func TestAgentNoMotionOnBlink(t *testing.T) {
	frame := image.NewRGBA(image.Rect(0, 0, 100, 100))
	shot := func() screen {
		var buf bytes.Buffer
		jpeg.Encode(&buf, frame, &jpeg.Options{Quality: 65})
		return screen{JPEG: buf.Bytes(), W: 100, H: 100}
	}
	before := shot()
	frame.Pix[0] = 255
	if changed(before, shot()) {
		t.Fatal("single pixel")
	}
	for i := 0; i < 5000; i++ {
		frame.Pix[i] = 255
	}
	if !changed(before, shot()) {
		t.Fatal("missed real change")
	}
}
func TestAgentWindowAndAliasSet(t *testing.T) {
	s, _ := (&demoDesktop{}).Inspect(t.Context())
	for _, name := range []string{"Chrome", "Zalo", "VS Code", "Notepad", "Edge"} {
		for _, action := range []string{"open", "switch", "minimize", "maximize", "restore", "close"} {
			if _, err := (agentAction{Tool: "window_system", Action: action, Target: name}).policy(s); err != nil {
				t.Fatal(name, action, err)
			}
		}
	}
	for _, op := range []string{"new_tab", "close_tab", "next_tab", "previous_tab"} {
		if _, err := (agentAction{Tool: "window_system", Action: op}).policy(s); err != nil {
			t.Fatal(op, err)
		}
	}
	if alias("VS Code") != "Visual Studio Code" || alias("Google Chrome") != "Chrome" {
		t.Fatal("aliases")
	}
}
func TestAgentSpokenVariantsNeedCorroboration(t *testing.T) {
	for _, pair := range [][3]string{{"Đóng cơ rồn.", "Đóng cờ rồn.", "Đóng Chrome."}, {"Tắc hẳng trình yệt.", "Tát hẳn trình duyệt.", "Tắt hẳn trình duyệt."}, {"Đóng cơ rồn.", "Đóng Edge.", "Đóng cơ rồn."}} {
		got := refineBrowserSpeech(pair[0], func() (string, error) { return pair[1], nil })
		if got != pair[2] {
			t.Fatal(pair, got)
		}
	}
}
func TestAgentApprovalScreenshotOnlyPC(t *testing.T) {
	c, _, _ := demoAgent()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	j := &agentJob{c: c, ctx: ctx, cancel: cancel, decision: make(chan bool, 1)}
	c.current = j
	c.state.Enabled = true
	x, y := 48, 42
	done := make(chan error, 1)
	go func() {
		done <- j.confirm("click", agentAction{Tool: "input_control", Action: "click", X: &x, Y: &y}, screen{W: 100, H: 100, JPEG: []byte("preview")})
	}()
	p := awaitChallenge(t, c)
	if p.X != 4850 || p.Y != 4250 || string(p.Preview) != "preview" || c.snapshot(true).Confirm != nil {
		t.Fatal(p)
	}
	c.stop("Dừng")
	if <-done == nil {
		t.Fatal("approved after stop")
	}
}
