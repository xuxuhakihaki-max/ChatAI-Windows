package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

const testHost = "192.168.50.24:18186"
const testPeer = "192.168.50.80:45678"

func wifiFixture() []lanNIC {
	return []lanNIC{{netip.MustParseAddr("192.168.50.24"), netip.MustParsePrefix("192.168.50.0/24"), "Wi-Fi"}}
}
func endpointRequest(r *http.Request, host, remote string) *http.Request {
	ad, _ := net.ResolveTCPAddr("tcp4", host)
	r.Host = host
	r.RemoteAddr = remote
	return r.WithContext(context.WithValue(r.Context(), http.LocalAddrContextKey, ad))
}
func phoneTestApp(t *testing.T) *app {
	t.Helper()
	prev := root
	root, _ = filepath.Abs("..")
	t.Cleanup(func() { root = prev })
	a := &app{s: state{ID: "mini", Session: "test-session", Phase: "ready", Device: "test"}}
	l := &lanMode{nic: wifiFixture()[0], port: "18186", detect: wifiFixture}
	l.renew(true)
	a.lan = l
	t.Cleanup(l.stop)
	return a
}
func lanCall(a *app, path, body, cookie string) *httptest.ResponseRecorder {
	method := "GET"
	if body != "" {
		method = "POST"
	}
	r := httptest.NewRequest(method, "https://"+testHost+path, strings.NewReader(body))
	r = endpointRequest(r, testHost, testPeer)
	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: phoneCookie, Value: cookie})
	}
	if method == "POST" {
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", "https://"+testHost)
	}
	r.Header.Set("X-ChatAI-Model", "mini")
	r.Header.Set("X-ChatAI-Session", "test-session")
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	return w
}
func pairFixture(t *testing.T, a *app, body string) string {
	t.Helper()
	w := lanCall(a, "/api/pair", body, "")
	if w.Code != 200 || len(w.Result().Cookies()) != 1 {
		t.Fatal(w.Code)
	}
	c := w.Result().Cookies()[0]
	if !c.Secure || c.Name != phoneCookie || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.MaxAge <= 0 || len(c.Value) != 48 {
		t.Fatal("bad session cookie")
	}
	return c.Value
}
func TestLANInterfaces(t *testing.T) {
	for _, addr := range []string{"127.0.0.1/8", "169.254.2.4/16", "203.0.113.8/24", "192.168.1.1/32", "100.65.0.1/10", "::1/128", "fe80::a/64", "fc00::1/64"} {
		if usableLAN(netip.MustParsePrefix(addr)) {
			t.Errorf("unwanted %s", addr)
		}
	}
	for _, addr := range []string{"192.168.0.14/24", "172.18.42.4/20", "10.0.0.21/8"} {
		if !usableLAN(netip.MustParsePrefix(addr)) {
			t.Error(addr)
		}
	}
	for _, name := range []string{"vEthernet (WSL)", "WireGuard", "VirtualBox Host-Only Network", "DockerNAT", "VMware Network Adapter VMnet8", "Tailscale", "Loopback", "Wi-Fi Direct 2", "OpenVPN TAP", "Bluetooth PAN"} {
		if adapterAllowed(name, net.FlagUp, nil) {
			t.Error(name)
		}
	}
	if !adapterAllowed("Ethernet 2", net.FlagUp, nil) || !adapterAllowed("Wi-Fi", net.FlagUp, nil) || adapterAllowed("Ethernet", net.FlagUp, net.HardwareAddr{0, 21, 93, 1, 2, 3}) || adapterAllowed("Wi-Fi", 0, nil) || adapterAllowed("Wi-Fi", net.FlagUp|net.FlagLoopback, nil) {
		t.Fatal("adapter flags")
	}
}
func TestLANOriginAndSubnet(t *testing.T) {
	a := phoneTestApp(t)
	for _, x := range []struct{ host, peer, local, origin string }{
		{addr, testPeer, testHost, base}, {testHost, "192.168.51.8:88", testHost, "https://" + testHost},
		{testHost, testPeer, "192.168.50.25:18186", "https://" + testHost},
		{testHost, testPeer, testHost, "https://other.invalid"}, {testHost, testPeer, testHost, ""},
		{"host.test:18186", testPeer, testHost, "https://host.test:18186"},
		{testHost, "203.0.113.2:123", testHost, "https://" + testHost},
	} {
		r := httptest.NewRequest("POST", "https://"+testHost+"/api/pair", strings.NewReader(fmt.Sprintf("{\"key\":%q}", a.lan.secret)))
		r = endpointRequest(r, x.local, x.peer)
		r.Host = x.host
		r.Header.Set("Origin", x.origin)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Error("unexpected origin", x, w.Code)
		}
	}
	if len(a.lan.devices) != 0 {
		t.Fatal("issued cookie")
	}
}
func TestLANAuthentication(t *testing.T) {
	a := phoneTestApp(t)
	if !regexp.MustCompile("^[0-9]{4}$").MatchString(a.lan.pin) {
		t.Fatal("bad PIN format")
	}
	for _, path := range []string{"/", "/api/pair", "/join.js", "/lan.css"} {
		w := lanCall(a, path, "", "")
		if w.Code != 200 || strings.Contains(w.Body.String(), a.lan.secret) || strings.Contains(w.Body.String(), a.s.Session) {
			t.Error(path, w.Code)
		}
	}
	for _, path := range []string{"/api/status", "/local.js", "/api/lan", "/app.js", "/api/id"} {
		if w := lanCall(a, path, "", ""); w.Code != 401 {
			t.Error(path, w.Code)
		}
	}
	for _, path := range []string{"/api/tts", "/api/voice/listen", "/api/quick", "/api/lan", "/v1/chat/completions", "/api/stop", "/api/exit"} {
		if w := lanCall(a, path, "{}", "bad"); w.Code != 401 {
			t.Error(path, w.Code)
		}
	}
	key := pairFixture(t, a, fmt.Sprintf("{\"pin\":%q}", a.lan.pin))
	if w := lanCall(a, "/local.js", "", key); w.Code != 200 || !strings.Contains(w.Body.String(), "window.ChatAIPhone=true") || !strings.Contains(w.Body.String(), "window.ChatAILocal=") || strings.Contains(w.Body.String(), a.lan.secret) {
		t.Fatal("LAN local.js")
	}
	if w := lanCall(a, "/api/status", "", key); w.Code != 200 || strings.Contains(w.Body.String(), "models") {
		t.Fatal("status")
	}
	for _, path := range []string{"/api/lan", "/api/exit", "/api/stop", "/api/start", "/api/check", "/api/check/cancel", "/api/voice/install"} {
		if w := lanCall(a, path, "{}", key); w.Code != 403 {
			t.Fatal(path, w.Code)
		}
	}
	for _, path := range []string{"/api/lan", "/api/id", "/start.html", "/connect.js"} {
		if w := lanCall(a, path, "", key); w.Code != 403 {
			t.Fatal(path, w.Code)
		}
	}
	if w := lanCall(a, "/api/voice/status", "{}", key); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if w := lanCall(a, "/api/quick", "{\"text\":\"Xin chào\"}", key); w.Code != 200 || !strings.Contains(w.Body.String(), "false") {
		t.Fatal(w.Code)
	}
	if w := lanCall(a, "/api/tts", "{}", key); w.Code != 400 {
		t.Fatal("not routed to speech handler")
	}
	if w := lanCall(a, "/v1/chat/completions", "{}", key); w.Code != 503 {
		t.Fatal("not routed to chat handler")
	}
}
func TestLANRotationAndRevocation(t *testing.T) {
	a := phoneTestApp(t)
	l := a.lan
	old := l.secret
	key := pairFixture(t, a, fmt.Sprintf("{\"key\":%q}", old))
	device := l.devices[key]
	r := httptest.NewRequest("GET", "https://"+testHost+"/local.js", nil)
	r = endpointRequest(r, testHost, "192.168.50.81:3333")
	r.AddCookie(&http.Cookie{Name: phoneCookie, Value: key})
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	if w.Code != 401 {
		t.Fatal("session moved to a new address")
	}
	l.renew(false)
	if device.ctx.Err() == nil || l.pin != "" || l.secret == old || lanCall(a, "/local.js", "", key).Code != 401 {
		t.Fatal("stale credential")
	}
	if lanCall(a, "/api/pair", fmt.Sprintf("{\"key\":%q}", old), "").Code != 403 {
		t.Fatal("old QR accepted")
	}
	if lanCall(a, "/api/pair", "{\"pin\":\"\"}", "").Code != 403 {
		t.Fatal("empty PIN accepted")
	}
	key = pairFixture(t, a, fmt.Sprintf("{\"key\":%q}", l.secret))
	if lanCall(a, "/api/unpair", "{}", key).Code != 200 || lanCall(a, "/api/status", "", key).Code != 401 {
		t.Fatal("logout")
	}
	key = pairFixture(t, a, fmt.Sprintf("{\"key\":%q}", l.secret))
	l.expire(time.Now().Add(deviceLife + time.Minute))
	if lanCall(a, "/local.js", "", key).Code != 401 {
		t.Fatal("expiry")
	}
}
func TestLANPINLimit(t *testing.T) {
	a := phoneTestApp(t)
	for i := 0; i < 5; i++ {
		if lanCall(a, "/api/pair", "{\"pin\":\"bad\"}", "").Code != 403 {
			t.Fatal(i)
		}
	}
	if lanCall(a, "/api/pair", fmt.Sprintf("{\"pin\":%q}", a.lan.pin), "").Code != 429 {
		t.Fatal("unlimited attempts")
	}
	pairFixture(t, a, fmt.Sprintf("{\"key\":%q}", a.lan.secret))
	a.lan.renew(true)
	pairFixture(t, a, fmt.Sprintf("{\"pin\":%q}", a.lan.pin))
}
func TestLANLiveBindAndRestore(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	a := &app{closing: make(chan struct{}, 1)}
	server := &http.Server{Handler: a}
	l := newLAN(server, ln, a.closing)
	a.lan = l
	l.detect = wifiFixture
	l.lanListen = testLANListen
	l.serve(ln)
	defer server.Close()
	defer l.stop()
	port := l.port
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 3 * time.Second}
	control := func(body string) map[string]any {
		r, _ := http.NewRequest("POST", "http://127.0.0.1:"+port+"/api/lan", strings.NewReader(body))
		r.Host = addr
		r.Header.Set("Origin", base)
		r.Header.Set("Content-Type", "application/json")
		res, e := client.Do(r)
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		var data map[string]any
		if json.NewDecoder(res.Body).Decode(&data) != nil || res.StatusCode != 200 {
			t.Fatal(res.StatusCode)
		}
		return data
	}
	for i := 0; i < 3; i++ {
		data := control("{\"enabled\":true,\"pin\":true}")
		if data["enabled"] != true || !strings.HasPrefix(data["link"].(string), "https://192.168.50.24:"+port+"/#join=") {
			t.Fatal("link")
		}
		l.mu.Lock()
		host := l.listener.Addr().String()
		active := l.https != nil && l.identity.ip == wifiFixture()[0].IP
		l.mu.Unlock()
		if !active || host != "127.0.0.1:"+port {
			t.Fatal(host)
		}
		if i == 2 {
			l.mu.Lock()
			l.detect = func() []lanNIC { return nil }
			l.mu.Unlock()
			l.checkNetwork()
		} else if data = control("{\"enabled\":false}"); data["enabled"] != false || data["link"] != nil {
			t.Fatal("disable")
		}
		l.mu.Lock()
		host = l.listener.Addr().String()
		active = l.https != nil
		l.mu.Unlock()
		if active || host != "127.0.0.1:"+port {
			t.Fatal(host)
		}
	}
	select {
	case <-a.closing:
		t.Fatal("PC stopped during toggle")
	default:
	}
}
func TestLANQuickWording(t *testing.T) {
	for cmd, kind := range map[string]string{"mở YouTube phát bài Bình minh": "play", "mở YouTube và phát video học Go": "play", "mở Zalo": "zalo", "tìm YouTube học Go": "youtube", "đóng tab": "tab", "tắt Chrome": "close"} {
		q, ok := parseQuick(cmd)
		if !ok || q.app != kind {
			t.Fatalf("%s: %+v", cmd, q)
		}
	}
}

func TestLANNoNetworkAndInvalidControl(t *testing.T) {
	l := &lanMode{detect: func() []lanNIC { return nil }, port: "18186"}
	a := &app{lan: l}
	for body, expected := range map[string]int{"{}": 400, "{\"enabled\":true,\"pin\":true}": 409, "{\"enabled\":true,\"ip\":\"8.8.8.8\"}": 409, "{\"enabled\":true,\"other\":\"x\"}": 400, "{\"enabled\":false}": 200} {
		r := endpointRequest(httptest.NewRequest("POST", base+"/api/lan", strings.NewReader(body)), addr, "127.0.0.1:4001")
		r.Header.Set("Origin", base)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != expected || l.secret != "" || l.nic.IP.IsValid() {
			t.Fatal(body, w.Code)
		}
	}
}
func TestLANCancelLiveChat(t *testing.T) {
	a := phoneTestApp(t)
	ready := make(chan struct{})
	cancelled := make(chan struct{})
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		w.(http.Flusher).Flush()
		close(ready)
		select {
		case <-r.Context().Done():
			close(cancelled)
		case <-time.After(4 * time.Second):
		}
	}))
	defer stub.Close()
	a.engine = &engine{url: stub.URL, key: "test"}
	key := pairFixture(t, a, fmt.Sprintf("{\"key\":%q}", a.lan.secret))
	done := make(chan struct{})
	go func() {
		defer close(done)
		lanCall(a, "/v1/chat/completions", "{\"stream\":true,\"messages\":[{\"role\":\"user\",\"content\":\"Xin chào\"}]}", key)
	}()
	select {
	case <-ready:
	case <-time.After(3 * time.Second):
		t.Fatal("no model stream")
	}
	a.lan.mu.Lock()
	a.lan.renew(true)
	a.lan.mu.Unlock()
	select {
	case <-cancelled:
	case <-time.After(3 * time.Second):
		t.Fatal("active phone request survived renewal")
	}
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("handler did not return")
	}
}
