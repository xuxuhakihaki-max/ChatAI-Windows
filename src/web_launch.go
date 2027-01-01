package main

import (
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Windows does not return a tab ID when a running browser accepts a URL.
// A one-use page on PC loopback gives just that tab a random title, long
// enough for the desktop controller to identify it before navigation.
const webHopPath = "/api/web-launch/"

type webHop struct {
	key, target, host string
	ready             chan struct{}
	once              sync.Once
	served            bool
}

func (h *webHop) marker() string  { return "CA-" + h.key[:20] }
func (h *webHop) address() string { return base + webHopPath + h.key }
func (h *webHop) proceed()        { h.once.Do(func() { close(h.ready) }) }

type hopStore struct {
	sync.Mutex
	pending map[string]*webHop
}

var browserLaunches hopStore

func (s *hopStore) issue(target string) *webHop {
	u, e := url.Parse(target)
	if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.ContainsAny(target, "\r\n\\\x00") {
		return nil
	}
	h := &webHop{key: token(), target: target, host: u.Hostname(), ready: make(chan struct{})}
	s.Lock()
	if s.pending == nil {
		s.pending = make(map[string]*webHop)
	}
	s.pending[h.key] = h
	s.Unlock()
	time.AfterFunc(time.Minute, func() { s.remove(h.key) })
	return h
}
func (s *hopStore) remove(key string) { s.Lock(); delete(s.pending, key); s.Unlock() }
func (s *hopStore) serve(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" || r.TLS != nil || r.Host != addr || !isPC(r) || r.URL.RawQuery != "" {
		http.NotFound(w, r)
		return
	}
	k := strings.TrimPrefix(r.URL.Path, webHopPath)
	key, ack := strings.CutSuffix(k, "/ready")
	s.Lock()
	h := s.pending[key]
	if h == nil || h.served != ack {
		s.Unlock()
		http.NotFound(w, r)
		return
	}
	if ack {
		delete(s.pending, key)
	} else {
		h.served = true
	}
	s.Unlock()
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if ack {
		select {
		case <-h.ready:
		case <-time.After(2100 * time.Millisecond):
		case <-r.Context().Done():
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'")
	fmt.Fprintf(w, `<!doctype html><html lang="vi"><meta charset="UTF-8"><meta name="color-scheme" content="light dark"><title>%s</title><body><p>Đang mở <a id="destination" rel="noreferrer" href="%s">%s</a>…</p><script src="/web-launch.js"></script></body></html>`, h.marker(), html.EscapeString(h.target), html.EscapeString(h.host))
}
