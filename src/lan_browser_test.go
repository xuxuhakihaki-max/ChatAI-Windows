package main

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// Test-only proxy for a second browser origin. Only a loopback socket may
// supply our simulated phone endpoint. No external proxying or Windows actions.
func TestLANBrowserOptIn(t *testing.T) {
	if os.Getenv("CHATAI_LAN_UI") != "1" || runtime.GOOS != "linux" {
		t.Skip("requires Linux, Chromium, zxing-cpp and speech sample")
	}
	prev := root
	defer func() { root = prev }()
	root, _ = filepath.Abs("..")
	source := root
	if dir := os.Getenv("CHATAI_TEST_BROWSER_SPEECH"); filepath.IsAbs(dir) {
		root = dir
		t.Setenv("LD_LIBRARY_PATH", filepath.Join(dir, "engine", "whisper"))
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"PC đã nhận câu hỏi.\"},\"finish_reason\":null}]}\n\ndata: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	defer upstream.Close()
	ln, e := net.Listen("tcp4", addr)
	if e != nil {
		t.Fatal(e)
	}
	a := &app{s: state{ID: "mini", Session: "test-session", Phase: "ready", Device: "CPU"}, closing: make(chan struct{}, 1), engine: &engine{url: upstream.URL, key: token()}}
	server := &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !endpoint(r.RemoteAddr).IsLoopback() {
			http.Error(w, "loopback only", 403)
			return
		}
		if r.Host == testHost && r.TLS != nil {
			r = endpointRequest(r, testHost, testPeer)
		}
		a.ServeHTTP(w, r)
	})}
	l := newLAN(server, ln, a.closing)
	a.lan = l
	l.detect = wifiFixture
	l.lanListen = testLANListen
	id, err := lanCertificate(wifiFixture()[0].IP, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	l.identity = id
	pin := sha256.Sum256(id.cert.Leaf.RawSubjectPublicKeyInfo)
	l.serve(ln)
	defer server.Close()
	defer l.stop()
	cmd := exec.CommandContext(t.Context(), "python", "-u", filepath.Join(source, "dev", "work", "core129", "pair_browser.py"))
	hop := browserLaunches.issue("https://example.org/test-129?a=1&b=2#demo")
	defer browserLaunches.remove(hop.key)
	cmd.Env = append(os.Environ(), "QA_HOP="+hop.address(), "QA_LAN_SPKI="+base64.StdEncoding.EncodeToString(pin[:]))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if e = cmd.Run(); e != nil {
		t.Fatal(e)
	}
}
