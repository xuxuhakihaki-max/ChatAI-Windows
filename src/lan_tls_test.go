package main

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

// The PC remains 127.0.0.1, the test phone connects to a different TLS
// socket. It sees the advertised private IP in the SAN, Host and Origin.
func testLANListen(network, address string) (net.Listener, error) {
	_, port, e := net.SplitHostPort(address)
	if e != nil {
		return nil, e
	}
	if endpoint(address) != wifiFixture()[0].IP {
		return nil, fmt.Errorf("not the selected address")
	}
	return net.Listen(network, net.JoinHostPort("127.0.0.2", port))
}

func TestLANCertificateIPAndLifecycle(t *testing.T) {
	ip := wifiFixture()[0].IP
	now := time.Now()
	c, e := newLANCredential(ip, now)
	if e != nil {
		t.Fatal(e)
	}
	id, e := readLANCredential(ip, c, now)
	if e != nil {
		t.Fatal(e)
	}
	ca, _ := x509.ParseCertificate(id.root)
	if ca.CheckSignatureFrom(ca) != nil || !ca.IsCA || !ca.MaxPathLenZero || len(ca.IPAddresses) != 1 || ca.VerifyHostname(ip.String()) != nil || id.cert.Leaf.VerifyHostname(ip.String()) != nil {
		t.Fatal("bad IP SAN or root")
	}
	if _, e := readLANCredential(netip.MustParseAddr("192.168.50.25"), c, now); e == nil {
		t.Fatal("stale IP")
	}
	if _, e := readLANCredential(ip, c, now.Add(366*24*time.Hour)); e == nil {
		t.Fatal("expired")
	}
	if _, e := newLANCredential(netip.MustParseAddr("8.8.8.8"), now); e == nil {
		t.Fatal("public address")
	}
	c.Key[0] ^= 1
	if _, e := readLANCredential(ip, c, now); e == nil {
		t.Fatal("modified key")
	}
}

func TestLANRejectPlainHTTP(t *testing.T) {
	a := phoneTestApp(t)
	for _, url := range []string{"http://" + testHost, "https://" + testHost} {
		r := endpointRequest(httptest.NewRequest("POST", url+"/api/pair", strings.NewReader("{}")), testHost, testPeer)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", "http://"+testHost)
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatal(url, w.Code)
		}
	}
	r := endpointRequest(httptest.NewRequest("GET", "http://"+testHost+"/", nil), testHost, testPeer)
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
	key := pairFixture(t, a, fmt.Sprintf("{\"pin\":%q}", a.lan.pin))
	if w := lanCall(a, "/api/lan/certificate", "", key); w.Code != 403 {
		t.Fatal(w.Code)
	}
}

func TestLANHandshakeAndTrust(t *testing.T) {
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer ln.Close()
	a := &app{closing: make(chan struct{}, 1)}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS != nil {
			r = endpointRequest(r, a.lan.host(), testPeer)
		}
		a.ServeHTTP(w, r)
	})}
	l := newLAN(server, ln, a.closing)
	a.lan = l
	l.detect = wifiFixture
	l.lanListen = testLANListen
	defer l.stop()
	ctrl := func(enable bool) map[string]any {
		r := endpointRequest(httptest.NewRequest("POST", base+"/api/lan", strings.NewReader(fmt.Sprintf("{\"enabled\":%t}", enable))), addr, "127.0.0.1:4000")
		r.Header.Set("Origin", base)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		var info map[string]any
		if json.Unmarshal(w.Body.Bytes(), &info) != nil || w.Code != 200 {
			t.Fatal(w.Code, w.Body)
		}
		return info
	}
	info := ctrl(true)
	newCert := info["fingerprint"].(string)
	r := endpointRequest(httptest.NewRequest("GET", base+"/api/lan/certificate?sha="+newCert, nil), addr, "127.0.0.1:50000")
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	ca, e := x509.ParseCertificate(w.Body.Bytes())
	if e != nil || !bytes.Equal(l.identity.root, w.Body.Bytes()) {
		t.Fatal("public certificate", e)
	}
	pool := x509.NewCertPool()
	pool.AddCert(ca)
	peer := "127.0.0.2:" + l.port
	conn, e := tls.Dial("tcp4", peer, &tls.Config{RootCAs: pool, ServerName: l.nic.IP.String(), MinVersion: tls.VersionTLS12})
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close()
	fmt.Fprintf(conn, "GET /api/pair HTTP/1.1\r\nHost: %s\r\nConnection: close\r\n\r\n", l.host())
	conn.SetReadDeadline(time.Now().Add(4 * time.Second))
	b, e := io.ReadAll(conn)
	if e != nil || !bytes.Contains(b, []byte("200 OK")) || !bytes.Contains(b, []byte("microphone=(self)")) {
		t.Fatalf("%v %s", e, b)
	}
	ctrl(false)
	if c, e := net.DialTimeout("tcp4", peer, time.Second); e == nil {
		c.Close()
		t.Fatal("LAN socket still open")
	}
	info2 := ctrl(true)
	if info2["fingerprint"] != newCert || info2["link"] == info["link"] {
		t.Fatal("identity reuse or link renewal")
	}
}

// A failed bind must not silently downgrade to HTTP, revoke a valid LAN
// prematurely or publish a new QR. A successful switch must replace all three
// of the old address, certificate and pairing secret.
func TestLANChangeIPAndBusyPort(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	l := newLAN(&http.Server{Handler: http.NotFoundHandler()}, ln, make(chan struct{}, 1))
	defer l.stop()
	old := wifiFixture()[0]
	next := old
	next.IP = netip.MustParseAddr("192.168.50.25")
	l.detect = func() []lanNIC { return []lanNIC{old, next} }
	busy := true
	l.lanListen = func(n, addr string) (net.Listener, error) {
		if endpoint(addr) == next.IP && busy {
			return nil, fmt.Errorf("occupied")
		}
		return net.Listen(n, "127.0.0.2:0")
	}
	selectIP := func(ip netip.Addr, want int) map[string]any {
		r := endpointRequest(httptest.NewRequest("POST", base+"/api/lan", strings.NewReader(fmt.Sprintf(`{"enabled":true,"ip":%q}`, ip.String()))), addr, "127.0.0.1:48800")
		w := httptest.NewRecorder()
		l.controls(w, r)
		if w.Code != want {
			t.Fatalf("switch %s: %d", ip, w.Code)
		}
		var out map[string]any
		if want == 200 && json.Unmarshal(w.Body.Bytes(), &out) != nil {
			t.Fatal(w.Body)
		}
		return out
	}
	before := selectIP(old.IP, 200)
	id, secret, server := l.identity, l.secret, l.https
	selectIP(next.IP, 409)
	if l.identity != id || l.secret != secret || l.https != server || l.nic != old {
		t.Fatal("failed switch replaced the active endpoint")
	}
	busy = false
	after := selectIP(next.IP, 200)
	if l.nic != next || l.identity == id || l.secret == secret || after["fingerprint"] == before["fingerprint"] || after["url"] != "https://"+net.JoinHostPort(next.IP.String(), l.port)+"/" {
		t.Fatal("stale connection info after switching IP")
	}
	cert := l.identity.cert.Leaf
	if cert.VerifyHostname(next.IP.String()) != nil || cert.VerifyHostname(old.IP.String()) == nil {
		t.Fatal("wrong SAN after switching IP")
	}
}
