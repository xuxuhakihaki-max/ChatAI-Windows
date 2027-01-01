package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var root string

const addr = "127.0.0.1:18186"
const base = "http://" + addr

type state struct {
	Phase, ID, Note, Device string
	P                       float64
}
type app struct {
	mu      sync.Mutex
	s       state
	engine  *engine
	cancel  context.CancelFunc
	last    time.Time
	closing chan struct{}
	stopped chan struct{}
}

func (a *app) finish(ctx context.Context, err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cancel = nil
	a.engine = nil
	if ctx.Err() != nil {
		a.s = state{Phase: "idle"}
	} else {
		a.s.Phase = "error"
		a.s.Note = err.Error()
	}
	close(a.stopped)
}
func send(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
func (a *app) status(w http.ResponseWriter) {
	a.mu.Lock()
	s := a.s
	a.mu.Unlock()
	type entry struct {
		model
		Total, Have int64
		Ready       bool
	}
	entries := []entry{}
	for _, m := range catalog {
		row := entry{model: m, Ready: true}
		for _, f := range m.Files {
			row.Total += f.Size
			if size(f.path()) == f.Size {
				row.Have += f.Size
			} else {
				row.Ready = false
				row.Have += min(size(f.path()+".part"), f.Size)
			}
		}
		entries = append(entries, row)
	}
	send(w, map[string]any{"state": s, "models": entries})
}
func (a *app) start(w http.ResponseWriter, r *http.Request) {
	var choice struct {
		ID  string
		CPU bool
	}
	if json.NewDecoder(r.Body).Decode(&choice) != nil {
		http.Error(w, "Lựa chọn không hợp lệ", 400)
		return
	}
	for _, m := range catalog {
		if m.ID != choice.ID {
			continue
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.cancel != nil {
			http.Error(w, "Hãy dừng phiên đang chạy.", 409)
			return
		}
		ctx, cancel := context.WithCancel(context.Background())
		a.cancel = cancel
		a.stopped = make(chan struct{})
		a.s = state{Phase: "loading", ID: m.ID}
		go a.run(ctx, m, !choice.CPU)
		send(w, true)
		return
	}
	http.Error(w, "Chọn lại mô hình", 400)
}
func (a *app) stop() {
	a.mu.Lock()
	cancel, stopped := a.cancel, a.stopped
	a.mu.Unlock()
	if cancel != nil {
		cancel()
		<-stopped
	}
}
func (a *app) chat(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	e := a.engine
	activeID := a.s.ID
	a.mu.Unlock()
	if id := r.Header.Get("X-ChatAI-Model"); id != "" && id != activeID {
		http.Error(w, "Mô hình đã thay đổi.", 409)
		return
	}
	if e == nil {
		http.Error(w, "Chưa mở mô hình", 503)
		return
	}
	b, err := io.ReadAll(r.Body)
	if err != nil || !json.Valid(b) {
		http.Error(w, "Nội dung quá lớn hoặc sai định dạng.", 400)
		return
	}
	var req struct {
		Messages []struct{ Content json.RawMessage }
	}
	if json.Unmarshal(b, &req) != nil || len(req.Messages) == 0 {
		http.Error(w, "Thiếu lời nhắn", 400)
		return
	}
	for _, m := range req.Messages {
		if len(m.Content) > 0 && m.Content[0] == '[' {
			var parts []struct {
				Type  string
				Image struct{ URL string } `json:"image_url"`
			}
			if json.Unmarshal(m.Content, &parts) != nil {
				http.Error(w, "Dữ liệu ảnh lỗi", 400)
				return
			}
			for _, p := range parts {
				if p.Type != "text" && !(p.Type == "image_url" && strings.HasPrefix(p.Image.URL, "data:image/jpeg;base64,")) {
					http.Error(w, "Chỉ nhận ảnh trên máy.", 400)
					return
				}
			}
		}
	}
	q, _ := http.NewRequestWithContext(r.Context(), "POST", e.url+"/v1/chat/completions", bytes.NewReader(b))
	q.Header.Set("Content-Type", "application/json")
	q.Header.Set("Authorization", "Bearer "+e.key)
	res, err := local.Do(q)
	if err != nil {
		http.Error(w, "Đã ngắt kết nối với mô hình.", 503)
		return
	}
	defer res.Body.Close()
	w.Header().Set("Content-Type", res.Header.Get("Content-Type"))
	w.WriteHeader(res.StatusCode)
	buf := make([]byte, 32768)
	for {
		n, err := res.Body.Read(buf)
		if n > 0 {
			if _, we := w.Write(buf[:n]); we != nil {
				return
			}
			http.NewResponseController(w).Flush()
		}
		if err != nil {
			break
		}
	}
}
func (a *app) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; worker-src 'self' blob:; connect-src 'self' blob: https://huggingface.co https://*.huggingface.co https://*.hf.co; frame-ancestors 'none'; base-uri 'none'; object-src 'none'")
	origin := r.Header.Get("Origin")
	if r.Host != addr || (origin != "" && origin != base) || (r.Method == "POST" && (origin != base || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json"))) {
		http.Error(w, "Từ chối yêu cầu bên ngoài", 403)
		return
	}
	a.mu.Lock()
	a.last = time.Now()
	s := a.s
	a.mu.Unlock()
	path := r.URL.Path
	if r.Method == "GET" {
		switch path {
		case "/api/status":
			a.status(w)
		case "/api/id":
			fmt.Fprint(w, "ChatAI-PC-1.1")
		case "/local.js":
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
			b, _ := json.Marshal(s)
			fmt.Fprintf(w, "window.ChatAIState=%s;", b)
			for _, m := range catalog {
				if s.ID == m.ID {
					fmt.Fprintf(w, "window.ChatAILocal=%q;window.ChatAIVision=%t;", m.Name, m.Vision)
				}
			}
		default:
			if path == "/" || path == "/index.html" {
				path = "/start.html"
			}
			if path == "/chatai.html" && s.Phase != "ready" {
				http.Redirect(w, r, "/", 302)
				return
			}
			if len(path) < 2 || strings.ContainsAny(path[1:], "/\\:") || strings.Contains(path, "..") {
				http.NotFound(w, r)
				return
			}
			switch filepath.Ext(path) {
			case ".mjs", ".js":
				w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			case ".woff":
				w.Header().Set("Content-Type", "font/woff")
			case ".wasm":
				w.Header().Set("Content-Type", "application/wasm")
			case ".css":
				w.Header().Set("Content-Type", "text/css; charset=utf-8")
			case ".html":
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
			}
			http.ServeFile(w, r, filepath.Join(root, "app", path[1:]))
		}
		return
	}
	if r.Method != "POST" {
		http.NotFound(w, r)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
	switch path {
	case "/api/start":
		a.start(w, r)
	case "/api/stop":
		a.stop()
		send(w, true)
	case "/api/exit":
		send(w, true)
		select {
		case a.closing <- struct{}{}:
		default:
		}
	case "/api/wiki":
		wiki(w, r)
	case "/api/docx":
		word(w, r)
	case "/v1/chat/completions":
		a.chat(w, r)
	default:
		http.NotFound(w, r)
	}
}
func main() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	root = filepath.Dir(exe)
	if size(filepath.Join(root, "app", "start.html")) == 0 || size(filepath.Join(root, "app", "app.js")) == 0 {
		alert("Hãy giải nén tất cả tệp rồi mở lại ChatAI.exe từ thư mục đã giải nén.")
		return
	}
	prepareOS()
	ln, err := net.Listen("tcp4", addr)
	if err != nil {
		c := &http.Client{Timeout: time.Second, CheckRedirect: local.CheckRedirect, Transport: local.Transport}
		if r, e := c.Get(base + "/api/id"); e == nil {
			defer r.Body.Close()
			b, _ := io.ReadAll(io.LimitReader(r.Body, 32))
			if string(b) == "ChatAI-PC-1.1" {
				openPage(base)
				return
			}
		}
		alert("Cổng 18186 đang được sử dụng. Hãy tắt phiên ChatAI trước rồi thử lại.")
		return
	}
	a := &app{s: state{Phase: "idle"}, closing: make(chan struct{}, 1), last: time.Now()}
	server := &http.Server{Handler: a, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 90 * time.Second}
	go func() {
		server.Serve(ln)
		select {
		case a.closing <- struct{}{}:
		default:
		}
	}()
	if len(os.Args) < 2 || os.Args[1] != "--no-browser" {
		openPage(base)
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	tick := time.NewTicker(15 * time.Second)
Loop:
	for {
		select {
		case <-a.closing:
			break Loop
		case <-sig:
			break Loop
		case <-tick.C:
			a.mu.Lock()
			idle := time.Since(a.last) > 5*time.Minute && a.s.Phase != "loading"
			a.mu.Unlock()
			if idle {
				break Loop
			}
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	server.Shutdown(ctx)
	a.stop()
}
