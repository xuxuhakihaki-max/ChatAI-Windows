package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	agentSteps   = 15
	agentRetries = 2
	chatOnly     = "CHAT_ONLY"
	agentOn      = "AGENT_ON"
	agentOff     = "AGENT_OFF"
)

type agentAction struct {
	Tool, Action, Target, Text string
	X, Y                       *int
}
type screen struct {
	accessErr                      error // UI Automation diagnostic, never passed to the planner
	focusID                        string
	win                            desktopWindow
	Left, Top, Width, Height, W, H int
	Title, Tree, Focus             string
	Password                       bool
	JPEG                           []byte
}
type agentDesktop interface {
	Inspect(context.Context) (screen, error)
	Execute(context.Context, agentAction, screen) (string, error)
}
type agentBrain interface {
	Classify(context.Context, string) (string, error)
	Next(context.Context, string, string, string, screen) (agentAction, error)
	Release() error
}
type agentLog struct {
	Step                 int
	Tool, Target, Result string
	OK                   bool
}
type challenge struct {
	expires          time.Time
	ID, Goal, Detail string
	Preview          []byte `json:",omitempty"`
	X, Y             int
}
type agentState struct {
	Epoch                         uint64
	Armed, Busy, Enabled, Waiting bool
	Phase, Model, Note            string
	Log                           []agentLog
	Confirm                       *challenge `json:",omitempty"`
}
type agentController struct {
	mu          sync.Mutex
	state       agentState
	brain       agentBrain
	desktop     agentDesktop
	current     *agentJob
	closing     bool
	quickPermit string
	quickText   string
	quickUntil  time.Time
	quickCancel context.CancelFunc
	wait        time.Duration
	deadline    time.Duration
}
type agentJob struct {
	c           *agentController
	ctx         context.Context
	cancel      context.CancelFunc
	goal, model string
	decision    chan bool
	armNext     bool
	done        chan struct{}
}
type agentReply struct {
	Handled, Quick bool
	Text, Intent   string
	Permit         string `json:",omitempty"`
}

func newAgent(b agentBrain, d agentDesktop) *agentController {
	return &agentController{brain: b, desktop: d, wait: 350 * time.Millisecond, deadline: 90 * time.Second, state: agentState{Model: "Auto", Phase: "Tắt"}}
}
func (c *agentController) snapshot(phone bool) agentState {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.state
	s.Log = append([]agentLog(nil), s.Log...)
	if phone {
		s.Confirm = nil
		for i := range s.Log {
			if s.Log[i].Tool == "ui_inspect" && s.Log[i].OK {
				s.Log[i].Result = "Đã đọc cửa sổ trên PC."
			}
		}
	}
	return s
}
func (c *agentController) stop(reason string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stopLocked(reason)
}
func (c *agentController) interruptSpeech() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.state.Enabled {
		return false
	}
	c.stopLocked("Đã dừng khi bạn cất tiếng.")
	return true
}
func (c *agentController) stopLocked(reason string) {
	c.clearQuickLocked()
	if c.quickCancel != nil {
		c.quickCancel()
	}
	wasEnabled := c.state.Enabled
	c.state.Epoch++
	c.state.Armed = false
	c.state.Enabled = false
	c.state.Waiting = false
	c.state.Confirm = nil
	c.state.Phase = "Tắt"
	c.state.Note = reason
	if c.current != nil {
		if wasEnabled && c.current.ctx.Err() == nil {
			n := 1
			if length := len(c.state.Log); length > 0 {
				n = min(agentSteps, c.state.Log[length-1].Step+1)
			}
			c.state.Log = append(c.state.Log, agentLog{n, "Agent", "Dừng", reason, false})
		}
		c.current.cancel()
	}
}

// Stop admission before HTTP shutdown. An unload must outlive the request
// that was cancelled, including a disconnected LAN browser.
func (c *agentController) shutdown(ctx context.Context) error {
	c.mu.Lock()
	c.closing = true
	c.stopLocked("Đang thoát.")
	j := c.current
	c.mu.Unlock()
	if j != nil {
		select {
		case <-j.done:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

func (c *agentController) clearQuickLocked() {
	c.quickPermit, c.quickText = "", ""
	c.quickUntil = time.Time{}
}

// Bind the second HTTP request to this turn's exact text. Stop or a mode
// change revokes the permit even if the browser has already received it.
func (c *agentController) claimQuick(parent context.Context, permit, text string) (context.Context, func(), bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closing || c.state.Busy || c.state.Armed || c.quickCancel != nil || parent.Err() != nil ||
		permit == "" || !constantEqual(c.quickPermit, permit) || !time.Now().Before(c.quickUntil) || c.quickText != strings.TrimSpace(text) {
		return nil, nil, false
	}
	c.clearQuickLocked()
	ctx, cancel := context.WithCancel(parent)
	c.quickCancel = cancel
	return ctx, func() {
		cancel()
		c.mu.Lock()
		c.quickCancel = nil
		c.mu.Unlock()
	}, true
}

func (c *agentController) approve(id string, yes bool) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	j := c.current
	if j == nil || j.ctx.Err() != nil || !c.state.Enabled || c.state.Confirm == nil || !time.Now().Before(c.state.Confirm.expires) || !constantEqual(c.state.Confirm.ID, id) {
		return false
	}
	c.state.Waiting = false
	c.state.Confirm = nil
	j.decision <- yes
	return true
}
func (j *agentJob) update(f func(*agentState)) bool {
	c := j.c
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.current != j || j.ctx.Err() != nil {
		return false
	}
	f(&c.state)
	return true
}
func (j *agentJob) phase(s string) { j.update(func(v *agentState) { v.Phase = s }) }
func (j *agentJob) confirm(detail string, a agentAction, screen screen) error {
	prompt := &challenge{ID: token(), Goal: j.goal, Detail: detail, expires: time.Now().Add(j.c.deadline)}
	if a.Tool == "input_control" && a.Action == "click" && a.X != nil && a.Y != nil {
		prompt.Preview = screen.JPEG
		prompt.X = (*a.X*10000 + 5000) / screen.W
		prompt.Y = (*a.Y*10000 + 5000) / screen.H
	}
	if !j.update(func(s *agentState) {
		s.Phase = "Chờ xác nhận trên PC"
		s.Confirm = prompt
		s.Waiting = true
	}) {
		return context.Canceled
	}
	timer := time.NewTimer(time.Until(prompt.expires))
	defer timer.Stop()
	select {
	case <-j.ctx.Done():
		return j.ctx.Err()
	case yes := <-j.decision:
		if !yes {
			return errors.New("Đã từ chối thao tác.")
		}
		return j.ctx.Err()
	case <-timer.C:
		return errors.New("Hết thời gian xác nhận. Chưa thực hiện thao tác.")
	}
}
func clipAgent(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "…"
}
func (j *agentJob) log(step int, a agentAction, result string, ok bool) {
	j.update(func(s *agentState) {
		s.Log = append(s.Log, agentLog{step, clipAgent(a.Tool, 28), clipAgent(strings.TrimSpace(a.Action+" "+a.Target), 68), clipAgent(result, 140), ok})
		if len(s.Log) > 48 {
			s.Log = s.Log[len(s.Log)-48:]
		}
	})
}
func (j *agentJob) finish() {
	c := j.c
	c.mu.Lock()
	c.state.Enabled = false
	c.state.Armed = j.armNext && j.ctx.Err() == nil
	c.state.Confirm = nil
	c.state.Waiting = false
	if j.ctx.Err() != nil && c.state.Note == "" {
		c.state.Note = "Đã ngắt tác vụ."
	}
	c.state.Phase = "Đang kết thúc tác vụ"
	j.cancel()
	c.mu.Unlock()
	// A fresh context is required for unload after Stop. Keep admission closed,
	// but never hold the controls lock while waiting for Ollama.
	err := c.brain.Release()
	c.mu.Lock()
	if err != nil {
		c.state.Note = "Chưa xác nhận Ollama đã nhả mô hình. Kiểm tra ollama ps."
	}
	c.state.Busy = false
	c.state.Phase = "Tắt"
	c.current = nil
	close(j.done)
	c.mu.Unlock()
}

var fastOff = regexp.MustCompile(`^(?:(?:hay|xin|lam on|ok|thoi) )?(?:dung(?: lai)?|thoi|huy|stop|ngung|tat agent|tat ai agent|ngat dieu khien|dung agent|quay ve chat|khong can nua|xong roi)(?: (?:di|nhe|nha|ngay|giup toi|giup minh|agent|tac vu|dieu khien|lai|het)){0,3}$`)

func agentStopText(t string) bool {
	plain := strings.Trim(folded(t), " .!?,…:;")
	for _, word := range strings.Fields(strings.ToLower(t)) {
		if strings.Trim(word, " .!?,…:;") == "đúng" || strings.Trim(word, " .!?,…:;") == "dùng" {
			return false
		}
	}
	switch plain {
	case "de toi tu lam", "de minh tu lam", "khong can dieu khien nua", "khong can ban lam nua", "tro ve che do chat", "quay lai chat thuong", "tat che do agent", "dung dieu khien may":
		return true
	}
	return fastOff.MatchString(plain)
}
func voiceStopText(t string) bool {
	if agentStopText(t) {
		return true
	}
	for _, word := range strings.FieldsFunc(strings.ToLower(t), func(r rune) bool { return strings.ContainsRune(" ,.!?…:;\t\n", r) }) {
		switch word {
		case "dừng", "thôi", "hủy", "huỷ", "stop":
			return true
		}
	}
	return false
}
func (c *agentController) voiceStop(t string) bool {
	if !voiceStopText(t) {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.state.Armed && !c.state.Busy {
		return false
	}
	c.stopLocked("Đã dừng bằng giọng nói.")
	return true
}

var multiAction = regexp.MustCompile(`(?:^| )(?:roi|va|sau do|tiep theo|giup toi go|gui|dat hang|xoa|nhap|bam|click|agent|dieu khien|may tinh|khoi dong lai)(?: |$)|[;\n]`)

func singleQuick(t string) bool {
	_, ok := parseQuick(t)
	return ok && !multiAction.MatchString(folded(t))
}
func (c *agentController) run(ctx context.Context, text string, epoch uint64, model string) agentReply {
	handled := func(s string) agentReply { return agentReply{Handled: true, Text: s, Intent: agentOff} }
	if agentStopText(text) {
		c.stop("Đã tắt Agent.")
		return handled("Đã dừng và ngắt quyền điều khiển.")
	}
	c.mu.Lock()
	if c.closing || ctx.Err() != nil || c.quickCancel != nil || c.state.Busy || epoch != c.state.Epoch {
		c.mu.Unlock()
		return handled("Đã có lệnh khác hoặc quyền đã đổi. Hãy kiểm tra trạng thái Agent.")
	}
	armed := c.state.Armed
	if model == "" {
		model = c.state.Model
	}
	if !agentModels[model] {
		c.mu.Unlock()
		return handled("Mô hình Agent không hợp lệ.")
	}
	// Preserve the 1.2.9 parser for explicit one-turn commands. The model
	// is never allowed to supply text to /quick or silently replay old turns.
	c.clearQuickLocked()
	if !armed && singleQuick(text) {
		key := token()
		c.quickPermit, c.quickText, c.quickUntil = key, strings.TrimSpace(text), time.Now().Add(15*time.Second)
		c.mu.Unlock()
		return agentReply{Quick: true, Permit: key}
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	j := &agentJob{c: c, ctx: ctx, cancel: cancel, goal: text, model: model, decision: make(chan bool, 1), done: make(chan struct{})}
	c.current = j
	c.state.Busy = true
	c.state.Note = ""
	c.state.Phase = "Đang hiểu yêu cầu"
	c.state.Model = model
	c.mu.Unlock()
	defer j.finish()
	go watchEscape(ctx, func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.current == j && j.ctx.Err() == nil {
			c.stopLocked("Đã dừng bằng Esc.")
		}
	})
	k := strings.Trim(folded(text), " .!?")
	if k == "bat agent" || k == "bat ai agent" || k == "mo agent" {
		c.mu.Lock()
		if ctx.Err() == nil {
			j.armNext = true
		}
		c.mu.Unlock()
		return agentReply{Handled: true, Text: "Agent sẵn sàng cho yêu cầu tiếp theo.", Intent: agentOn}
	}
	intent, err := c.brain.Classify(ctx, text)
	if ctx.Err() != nil {
		return handled("Đã ngắt tác vụ.")
	}
	if err != nil {
		j.update(func(s *agentState) {
			s.Note = "Chưa kết nối được bộ phân loại. Hãy mở Ollama và kiểm tra qwen3:8b. Chat thường vẫn hoạt động."
		})
		if armed || strings.Contains(k, "agent") || multiAction.MatchString(k) && looksLikeTask(k) {
			return handled("Chưa phân loại được lệnh. Kiểm tra Ollama và chạy ollama pull qwen3:8b. Không thao tác trên máy.")
		}
		return agentReply{Intent: chatOnly}
	}
	if intent == agentOff {
		c.stop("Đã ngắt điều khiển.")
		return handled("Đã tắt Agent. Bạn có thể tiếp tục trò chuyện.")
	}
	if intent != agentOn {
		return agentReply{Intent: chatOnly}
	}
	if !j.update(func(s *agentState) {
		s.Enabled = true
		s.Armed = false
		s.Log = nil
		s.Phase = "Đang lập kế hoạch"
	}) {
		return handled("Đã ngắt tác vụ.")
	}
	answer, err := j.loop()
	if ctx.Err() != nil {
		return handled("Đã ngắt tác vụ. Không thực hiện bước tiếp theo.")
	}
	if err != nil {
		answer = "Agent đã dừng. " + err.Error()
	}
	return agentReply{Handled: true, Text: answer, Intent: agentOn}
}
func looksLikeTask(k string) bool {
	for _, v := range []string{"mo ", "tat ", "dong ", "go ", "nhap ", "gui ", "xoa ", "chay ", "dieu khien", "man hinh"} {
		if strings.Contains(k, v) {
			return true
		}
	}
	return false
}

func (c *agentController) api(w http.ResponseWriter, r *http.Request, phone bool) {
	var p struct {
		Text, Model, ID string
		Approve, On     bool
		Epoch           uint64
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10))
	d.DisallowUnknownFields()
	if d.Decode(&p) != nil || d.Decode(&struct{}{}) != io.EOF {
		http.Error(w, "Dữ liệu không hợp lệ.", 400)
		return
	}
	switch r.URL.Path {
	case "/api/agent/state":
	case "/api/agent/stop":
		c.stop("Đã ngắt điều khiển.")
	case "/api/agent/confirm":
		if phone || !c.approve(p.ID, p.Approve) {
			http.Error(w, "Xác nhận không còn hiệu lực.", 403)
			return
		}
	case "/api/agent/settings":
		c.mu.Lock()
		if c.closing || c.quickCancel != nil || c.state.Busy || !agentModels[p.Model] || p.Epoch != c.state.Epoch {
			c.mu.Unlock()
			http.Error(w, "Trạng thái đã thay đổi.", 409)
			return
		}
		c.clearQuickLocked()
		c.state.Armed = p.On
		c.state.Model = p.Model
		c.state.Epoch++
		c.state.Note = ""
		c.mu.Unlock()
	case "/api/agent/run":
		text := strings.TrimSpace(p.Text)
		if text == "" || utf8.RuneCountInString(text) > 6000 {
			http.Error(w, "Yêu cầu trống hoặc quá dài.", 400)
			return
		}
		send(w, c.run(r.Context(), text, p.Epoch, p.Model))
		return
	default:
		http.NotFound(w, r)
		return
	}
	send(w, c.snapshot(phone))
}
