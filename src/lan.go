package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Bind only to the selected local address. Never derive the allowed host from HTTP headers.
type lanNIC struct {
	IP     netip.Addr
	Prefix netip.Prefix
	Name   string
}

func adapterAllowed(name string, flags net.Flags, mac net.HardwareAddr) bool {
	if flags&net.FlagUp == 0 || flags&(net.FlagLoopback|net.FlagPointToPoint) != 0 {
		return false
	}
	lower := strings.ToLower(name)
	for _, s := range []string{"virtual", "vethernet", "vbox", "vmware", "vmnet", "hyper-v", "docker", "wsl", "loopback", "tunnel", "tailscale", "zerotier", "wireguard", "vpn", "hamachi", "bluetooth", "wi-fi direct", "pseudo", "teredo", "nordlynx", "veth", "wintun", "tap-", "tap_", "npcap", "host-only", "bridge", "isatap", "local area connection*"} {
		if strings.Contains(lower, s) {
			return false
		}
	}
	if strings.HasPrefix(lower, "tun") || strings.HasPrefix(lower, "utun") {
		return false
	}
	if len(mac) >= 3 {
		switch mac[:3].String() {
		case "00:15:5d", "00:50:56", "00:0c:29", "00:05:69", "00:1c:14", "08:00:27", "52:54:00":
			return false
		}
	}
	return true
}
func usableLAN(p netip.Prefix) bool {
	ip := p.Addr()
	return ip.Is4() && ip.IsPrivate() && !ip.IsLoopback() && p.Bits() >= 8 && p.Bits() <= 30
}
func lanInterfaces() []lanNIC {
	interfaces, _ := net.Interfaces()
	var out []lanNIC
	for _, i := range interfaces {
		if !adapterAllowed(i.Name, i.Flags, i.HardwareAddr) {
			continue
		}
		addresses, _ := i.Addrs()
		for _, raw := range addresses {
			p, e := netip.ParsePrefix(raw.String())
			if e != nil || !usableLAN(p) {
				continue
			}
			nic := lanNIC{p.Addr(), p.Masked(), i.Name}
			if strings.Contains(strings.ReplaceAll(strings.ToLower(i.Name), "-", ""), "wifi") || strings.HasPrefix(strings.ToLower(i.Name), "wl") {
				out = append([]lanNIC{nic}, out...)
			} else {
				out = append(out, nic)
			}
		}
	}
	return out
}
func endpoint(a string) netip.Addr {
	host, _, e := net.SplitHostPort(a)
	if e != nil {
		return netip.Addr{}
	}
	ip, _ := netip.ParseAddr(host)
	return ip.Unmap()
}
func localIP(r *http.Request) netip.Addr {
	local, _ := r.Context().Value(http.LocalAddrContextKey).(net.Addr)
	if local == nil {
		return netip.Addr{}
	}
	return endpoint(local.String())
}
func isPC(r *http.Request) bool {
	return endpoint(r.RemoteAddr).IsLoopback() && localIP(r).IsLoopback()
}

type lanDevice struct {
	ip     netip.Addr
	until  time.Time
	ctx    context.Context
	cancel context.CancelFunc
}
type lanMode struct {
	mu          sync.Mutex
	server      *http.Server
	listener    net.Listener // permanent PC loopback listener
	https       *http.Server
	tlsSocket   net.Listener
	lanListen   func(string, string) (net.Listener, error)
	identity    *lanIdentity
	port        string
	closing     chan struct{}
	stopped     bool
	detect      func() []lanNIC
	nic         lanNIC
	secret, pin string
	devices     map[string]lanDevice
	misses      map[netip.Addr]int
	totalMisses int
}

const phoneCookie = "__Host-chatai_lan128"
const deviceLife = 8 * time.Hour

func newLAN(server *http.Server, ln net.Listener, closing chan struct{}) *lanMode {
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	return &lanMode{server: server, listener: ln, closing: closing, detect: lanInterfaces, port: port, lanListen: net.Listen}
}

// The PC listener and its existing HTTP origin never change.
func (l *lanMode) serve(ln net.Listener) {
	go func() {
		err := l.server.Serve(ln)
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.listener == ln && !l.stopped && err != nil && !errors.Is(err, http.ErrServerClosed) {
			select {
			case l.closing <- struct{}{}:
			default:
			}
		}
	}()
}
func (l *lanMode) revoke() {
	for _, s := range l.devices {
		s.cancel()
	}
	l.devices = make(map[string]lanDevice)
	l.misses = make(map[netip.Addr]int)
	l.totalMisses = 0
	l.secret = ""
	l.pin = ""
}

// Caller holds l.mu. Never redirect an unauthenticated plaintext request to
// HTTPS. A bind or certificate error must not disrupt the PC listener.
func (l *lanMode) disconnect() {
	l.revoke()
	l.nic = lanNIC{}
	if srv := l.https; srv != nil {
		l.https = nil
		_ = l.tlsSocket.Close()
		l.tlsSocket = nil
		_ = srv.Close()
	}
}
func (l *lanMode) enableHTTPS(nic lanNIC) error {
	if l.stopped {
		return errors.New("ChatAI đang thoát.")
	}
	if !nic.IP.Is4() || !nic.IP.IsPrivate() || !nic.Prefix.Contains(nic.IP) {
		return errors.New("Địa chỉ nội bộ không hợp lệ.")
	}
	now := time.Now()
	id := l.identity
	if id == nil || id.ip != nic.IP || now.Before(id.cert.Leaf.NotBefore) || !now.Before(id.cert.Leaf.NotAfter) {
		var err error
		id, err = lanCertificate(nic.IP, now)
		if err != nil {
			return errors.New("Không tạo được chứng chỉ HTTPS nội bộ. Kiểm tra ngày giờ trên PC.")
		}
	}
	if l.https != nil && l.nic.IP == nic.IP && id == l.identity {
		return nil
	}
	ln, err := l.lanListen("tcp4", net.JoinHostPort(nic.IP.String(), l.port))
	if err != nil {
		return errors.New("Không mở được cổng HTTPS trên IP đã chọn. Kiểm tra mạng và cổng " + l.port + ".")
	}
	cfg := &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{id.cert}, NextProtos: []string{"http/1.1"}}
	srv := &http.Server{Handler: l.server.Handler, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 90 * time.Second, TLSConfig: cfg}
	l.disconnect()
	l.identity = id
	l.https = srv
	l.tlsSocket = ln
	go func() {
		// Serve on a TLS-only listener. Close() before Serve() is also safe.
		_ = srv.Serve(tls.NewListener(ln, cfg))
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.https == srv {
			l.disconnect()
		}
	}()
	return nil
}
func (l *lanMode) stop() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.stopped = true
	l.disconnect()
	l.identity = nil
}
func (l *lanMode) expire(now time.Time) {
	for k, s := range l.devices {
		if !now.Before(s.until) {
			s.cancel()
			delete(l.devices, k)
		}
	}
}
func (l *lanMode) checkNetwork() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.nic.IP.IsValid() {
		return
	}
	l.expire(time.Now())
	for _, nic := range l.detect() {
		if l.nic == nic && l.identity != nil && time.Now().Before(l.identity.cert.Leaf.NotAfter) {
			return
		}
	}
	// Reconnecting to another network should never grant it the previous link.
	l.disconnect()
}
func (l *lanMode) host() string { return net.JoinHostPort(l.nic.IP.String(), l.port) }
func (l *lanMode) renew(pin bool) {
	l.revoke()
	l.secret = token()
	if pin {
		n, err := rand.Int(rand.Reader, big.NewInt(10000))
		if err == nil {
			l.pin = fmt.Sprintf("%04d", n.Int64())
		}
	}
}
func (l *lanMode) controls(w http.ResponseWriter, r *http.Request) {
	if !isPC(r) {
		http.Error(w, "Chỉ có thể thay đổi trên PC.", 403)
		return
	}
	var change struct {
		Enabled *bool
		PIN     bool
		IP      string
		Renew   bool
	}
	if r.Method == "POST" {
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
		d.DisallowUnknownFields()
		if d.Decode(&change) != nil || d.Decode(&struct{}{}) != io.EOF || change.Enabled == nil {
			http.Error(w, "Thiếu lựa chọn kết nối.", 400)
			return
		}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	nics := l.detect()
	if change.Enabled != nil {
		if !*change.Enabled {
			l.disconnect()
		} else {
			var selected lanNIC
			for _, nic := range nics {
				if change.IP == "" || change.IP == nic.IP.String() {
					selected = nic
					break
				}
			}
			if !selected.IP.IsValid() {
				http.Error(w, "Chưa thấy địa chỉ LAN. Hãy kiểm tra Wi-Fi hoặc cáp mạng rồi thử lại.", 409)
				return
			}
			if err := l.enableHTTPS(selected); err != nil {
				http.Error(w, err.Error(), 409)
				return
			}
			if selected != l.nic || change.Renew || change.PIN != (l.pin != "") || l.secret == "" {
				l.nic = selected
				l.renew(change.PIN)
			}
		}
	}
	l.expire(time.Now())
	adapters := []map[string]string{}
	for _, nic := range nics {
		adapters = append(adapters, map[string]string{"ip": nic.IP.String(), "name": nic.Name})
	}
	data := map[string]any{"enabled": l.nic.IP.IsValid(), "adapters": adapters, "count": len(l.devices)}
	if l.nic.IP.IsValid() {
		u := "https://" + l.host()
		if l.identity != nil {
			data["fingerprint"] = fmt.Sprintf("%X", sha256.Sum256(l.identity.root))
		}
		u += "/"
		data["url"] = u
		data["link"] = u + "#join=" + l.secret
		data["pin"] = l.pin
		data["ip"] = l.nic.IP.String()
		data["locked"] = l.totalMisses >= 10
	}
	send(w, data)
}
func constantEqual(a, b string) bool {
	return a != "" && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
func (l *lanMode) pair(w http.ResponseWriter, r *http.Request, ip netip.Addr, generation string) {
	var input struct{ PIN, Key string }
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	d.DisallowUnknownFields()
	if d.Decode(&input) != nil || d.Decode(&struct{}{}) != io.EOF {
		http.Error(w, "Dữ liệu không hợp lệ.", 400)
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if !constantEqual(l.secret, generation) {
		http.Error(w, "Mã kết nối đã thay đổi.", 403)
		return
	}
	if !constantEqual(l.secret, input.Key) {
		if input.Key != "" || l.pin == "" {
			http.Error(w, "Hãy quét mã QR mới trên PC.", 403)
			return
		}
		if l.totalMisses >= 10 || l.misses[ip] >= 5 {
			http.Error(w, "Đã khóa nhập PIN. Quét QR hoặc đổi mã trên PC.", 429)
			return
		}
		if !constantEqual(l.pin, input.PIN) {
			l.misses[ip]++
			l.totalMisses++
			http.Error(w, "PIN chưa đúng. Kiểm tra lại mã trên PC.", 403)
			return
		}
	}
	l.expire(time.Now())
	if old, e := r.Cookie(phoneCookie); e == nil {
		if d, found := l.devices[old.Value]; found && d.ip == ip {
			d.cancel()
			delete(l.devices, old.Value)
		}
	}
	if len(l.devices) >= 12 {
		http.Error(w, "Đã đủ thiết bị. Hãy đổi mã trên PC.", 429)
		return
	}
	key := token()
	ctx, cancel := context.WithTimeout(context.Background(), deviceLife)
	l.devices[key] = lanDevice{ip, time.Now().Add(deviceLife), ctx, cancel}
	http.SetCookie(w, &http.Cookie{Name: phoneCookie, Value: key, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode, MaxAge: int(deviceLife.Seconds())})
	send(w, map[string]bool{"ok": true})
}
func remoteAPI(path string) bool {
	switch path {
	case "/api/agent/state", "/api/agent/run", "/api/agent/stop", "/api/agent/settings", "/api/web", "/api/quick", "/api/voice/listen", "/api/voice/status", "/api/tts", "/api/wiki", "/api/docx", "/v1/chat/completions":
		return true
	}
	return false
}
func serveJoin(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, filepath.Join(root, "app", "join.html"))
}
func (a *app) remote(w http.ResponseWriter, r *http.Request) {
	l := a.lan
	ip, local := endpoint(r.RemoteAddr), localIP(r)
	l.mu.Lock()
	host, scope, secret := l.host(), l.nic, l.secret
	origin := r.Header.Get("Origin")
	valid := r.TLS != nil && secret != "" && local == scope.IP && ip.Is4() && ip.IsPrivate() && scope.Prefix.Contains(ip) &&
		r.Host == host && (origin == "" || origin == "https://"+host)
	if !valid {
		l.mu.Unlock()
		http.Error(w, "Kết nối LAN không hợp lệ.", 403)
		return
	}
	w.Header().Set("Permissions-Policy", "microphone=(self), camera=()")
	path := r.URL.Path
	post := r.Method == "POST"
	if (r.Method != "GET" && !post) || post && (origin == "" || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")) {
		l.mu.Unlock()
		http.Error(w, "Yêu cầu không hợp lệ.", 403)
		return
	}
	if post && path == "/api/pair" {
		l.mu.Unlock()
		l.pair(w, r, ip, secret)
		return
	}
	var key string
	if c, err := r.Cookie(phoneCookie); err == nil {
		key = c.Value
	}
	dev, found := l.devices[key]
	signed := found && dev.ip == ip && dev.ctx.Err() == nil && time.Now().Before(dev.until)
	if post && path == "/api/unpair" && signed {
		dev.cancel()
		delete(l.devices, key)
		l.mu.Unlock()
		http.SetCookie(w, &http.Cookie{Name: phoneCookie, Path: "/", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
		send(w, true)
		return
	}
	pinEnabled := l.pin != ""
	l.mu.Unlock()
	if !post {
		switch path {
		case "/", "/join.html", "/index.html":
			serveJoin(w, r)
			return
		case "/join.js", "/lan.css", "/400Regular.woff", "/700Bold.woff", "/chat-192.png":
			http.ServeFile(w, r, filepath.Join(root, "app", path[1:]))
			return
		case "/api/pair":
			send(w, map[string]bool{"connected": signed, "pin": pinEnabled})
			return
		case "/chatai.html":
			if !signed {
				http.Redirect(w, r, "/", 302)
				return
			}
		}
	}
	if !signed {
		http.Error(w, "Hãy kết nối lại với PC.", 401)
		return
	}
	// PC-only actions never reach their handlers, even with a valid phone session.
	if post && !remoteAPI(path) || !post && (strings.HasPrefix(path, "/api/") && path != "/api/status" || path == "/start.html" || path == "/start.js" || path == "/connect.js") {
		http.Error(w, "Thao tác này chỉ thực hiện trên PC.", 403)
		return
	}
	ctx, cancel := context.WithCancel(r.Context())
	stop := context.AfterFunc(dev.ctx, cancel)
	defer stop()
	defer cancel()
	if dev.ctx.Err() != nil {
		http.Error(w, "Phiên đã kết thúc.", 401)
		return
	}
	if !post && path == "/api/status" {
		a.mu.Lock()
		s := a.s
		a.last = time.Now()
		a.mu.Unlock()
		s.Note = ""
		send(w, map[string]state{"state": s})
		return
	}
	if post && path == "/v1/chat/completions" && (r.Header.Get("X-ChatAI-Session") == "" || r.Header.Get("X-ChatAI-Model") == "") {
		http.Error(w, "Thiếu phiên mô hình.", 409)
		return
	}
	a.authorized(w, r.WithContext(ctx), true)
}
