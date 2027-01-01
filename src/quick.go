package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Only direct, single-turn user text reaches this parser. No caller can pass
// a raw executable path, arbitrary URI scheme or shell arguments to Windows.
type quickIntent struct{ app, query string }

var quickOpen = regexp.MustCompile(`(?i)^(?:hãy |hay )?(?:mở|mo)(?: giúp (?:tôi|mình|tao))? (?:ứng dụng )?(youtube|you tube|zalo|za lô|chrome|google chrome|google)(?: (?:đi|lên|giúp tôi|giúp mình|giúp tao))?[.!?…]*$`)
var quickFind = regexp.MustCompile(`(?i)^(?:hãy |hay )?(?:tìm|tim)(?: kiếm| kiem)?(?: trên| tren)? (google|youtube|you tube)(?:\s*[:：]\s*|\s+)(.+)$`)

func parseQuick(text string) (quickIntent, bool) {
	if len(text) > 4096 || !utf8.ValidString(text) || strings.ContainsAny(text, "\r\n\x00") {
		return quickIntent{}, false
	}
	text = strings.TrimSpace(text)
	if m := quickFind.FindStringSubmatch(text); m != nil {
		q := strings.TrimSpace(m[2])
		if q != "" {
			return quickIntent{strings.ReplaceAll(strings.ToLower(m[1]), " ", ""), q}, true
		}
	}
	if m := quickOpen.FindStringSubmatch(strings.Join(strings.Fields(text), " ")); m != nil {
		k := strings.ToLower(m[1])
		switch k {
		case "google chrome":
			k = "chrome"
		case "you tube":
			k = "youtube"
		case "za lô":
			k = "zalo"
		}
		return quickIntent{k, ""}, true
	}
	return parseDesktop(strings.Join(strings.Fields(text), " "))
}

func (q quickIntent) website() string {
	switch q.app {
	case "youtube", "play":
		if q.query != "" {
			return "https://www.youtube.com/results?search_query=" + url.QueryEscape(q.query)
		}
		return "https://www.youtube.com/"
	case "google", "chrome":
		if q.query != "" {
			return "https://www.google.com/search?q=" + url.QueryEscape(q.query)
		}
		return "https://www.google.com/"
	}
	return ""
}

var quickGate struct {
	sync.Mutex
	last time.Time
	busy bool
}

func quickCommand(w http.ResponseWriter, r *http.Request, launch func(quickIntent) string) {
	quickWithAgent(w, r, nil, func(_ context.Context, q quickIntent) string { return launch(q) })
}
func quickWithAgent(w http.ResponseWriter, r *http.Request, c *agentController, launch func(context.Context, quickIntent) string) {
	var input struct{ Text, Permit string }
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	d.DisallowUnknownFields()
	if d.Decode(&input) != nil || d.Decode(&struct{}{}) != io.EOF {
		http.Error(w, "Lệnh không hợp lệ.", 400)
		return
	}
	q, ok := parseQuick(input.Text)
	if !ok {
		send(w, map[string]bool{"handled": false})
		return
	}
	ctx := r.Context()
	if c != nil {
		var release func()
		ctx, release, ok = c.claimQuick(ctx, input.Permit, input.Text)
		if !ok {
			http.Error(w, "Lệnh đã hết hiệu lực. Hãy kiểm tra trạng thái Agent.", 409)
			return
		}
		defer release()
	}
	quickGate.Lock()
	allowed := !quickGate.busy && time.Since(quickGate.last) > 450*time.Millisecond
	if allowed {
		quickGate.last = time.Now()
		quickGate.busy = true
		defer func() { quickGate.Lock(); quickGate.busy = false; quickGate.Unlock() }()
	}
	quickGate.Unlock()
	if ctx.Err() != nil {
		return
	}
	msg := "Vui lòng chờ một chút trước khi gửi lệnh tiếp theo."
	if allowed {
		msg = launch(ctx, q)
	}
	send(w, map[string]any{"handled": true, "text": msg})
}
