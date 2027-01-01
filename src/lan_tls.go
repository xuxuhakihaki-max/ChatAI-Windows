package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"time"
)

// Each IP gets its own self-signed trust anchor and a distinct server key.
// The CA private key exists only during issuance. It is never exported or stored.
// Both certificates contain exactly one IP SAN. The optional .cer contains
// just the public anchor, for phones that require explicit device trust.
type lanCredential struct{ Root, Leaf, Key []byte }
type lanIdentity struct {
	ip   netip.Addr
	root []byte
	cert tls.Certificate
}

func newLANCredential(ip netip.Addr, now time.Time) (lanCredential, error) {
	var data lanCredential
	if !ip.Is4() || !ip.IsPrivate() {
		return data, errors.New("Cần IPv4 LAN riêng.")
	}
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return data, err
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return data, err
	}
	serial := func() (*big.Int, error) {
		n, e := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 126))
		if e != nil {
			return nil, e
		}
		return n.Add(n, big.NewInt(1)), nil
	}
	first, err := serial()
	if err != nil {
		return data, err
	}
	second, err := serial()
	if err != nil {
		return data, err
	}
	ips := []net.IP{net.IP(ip.AsSlice())}
	ca := &x509.Certificate{SerialNumber: first, Subject: pkix.Name{CommonName: "ChatAI LAN " + ip.String() + " CA"},
		NotBefore: now.Add(-10 * time.Minute), NotAfter: now.Add(365 * 24 * time.Hour), IPAddresses: ips,
		KeyUsage: x509.KeyUsageCertSign, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true, IsCA: true, MaxPathLenZero: true,
		PermittedDNSDomainsCritical: true, PermittedIPRanges: []*net.IPNet{{IP: ips[0], Mask: net.CIDRMask(32, 32)}}}
	data.Root, err = x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey)
	if err != nil {
		return data, err
	}
	ca, err = x509.ParseCertificate(data.Root)
	if err != nil {
		return data, err
	}
	leaf := &x509.Certificate{SerialNumber: second, Subject: pkix.Name{CommonName: ip.String()},
		NotBefore: ca.NotBefore, NotAfter: ca.NotAfter, IPAddresses: ips,
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true}
	data.Leaf, err = x509.CreateCertificate(rand.Reader, leaf, ca, &key.PublicKey, caKey)
	if err != nil {
		return data, err
	}
	data.Key, err = x509.MarshalPKCS8PrivateKey(key)
	return data, err
}
func readLANCredential(ip netip.Addr, data lanCredential, now time.Time) (*lanIdentity, error) {
	invalid := errors.New("Chứng chỉ LAN không hợp lệ hoặc đã hết hạn.")
	ca, e := x509.ParseCertificate(data.Root)
	if e != nil || !ca.IsCA || ca.CheckSignatureFrom(ca) != nil || ca.VerifyHostname(ip.String()) != nil || len(ca.IPAddresses) != 1 {
		return nil, invalid
	}
	leaf, e := x509.ParseCertificate(data.Leaf)
	if e != nil || leaf.IsCA || len(leaf.IPAddresses) != 1 || len(leaf.DNSNames) != 0 || !leaf.NotAfter.After(now.Add(24*time.Hour)) {
		return nil, invalid
	}
	pool := x509.NewCertPool()
	pool.AddCert(ca)
	if _, e = leaf.Verify(x509.VerifyOptions{Roots: pool, DNSName: ip.String(), CurrentTime: now}); e != nil {
		return nil, invalid
	}
	v, e := x509.ParsePKCS8PrivateKey(data.Key)
	if e != nil {
		return nil, invalid
	}
	key, ok := v.(*ecdsa.PrivateKey)
	if !ok || !key.PublicKey.Equal(leaf.PublicKey) || key.PublicKey.Equal(ca.PublicKey) {
		return nil, invalid
	}
	return &lanIdentity{ip: ip, root: data.Root, cert: tls.Certificate{Certificate: [][]byte{data.Leaf, data.Root}, PrivateKey: key, Leaf: leaf}}, nil
}

func lanCertificate(ip netip.Addr, now time.Time) (*lanIdentity, error) {
	raw := loadLANKey(ip.String())
	if len(raw) != 0 {
		var c lanCredential
		if json.Unmarshal(raw, &c) == nil {
			if id, e := readLANCredential(ip, c, now); e == nil {
				return id, nil
			}
		}
	}
	c, err := newLANCredential(ip, now)
	if err != nil {
		return nil, err
	}
	id, err := readLANCredential(ip, c, now)
	if err != nil {
		return nil, err
	}
	if packed, e := json.Marshal(c); e == nil {
		storeLANKey(ip.String(), packed)
	}
	return id, nil
}

func (l *lanMode) downloadCertificate(w http.ResponseWriter, r *http.Request) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !isPC(r) || r.Method != "GET" || l.https == nil || l.identity == nil || r.URL.Query().Get("sha") != fmt.Sprintf("%X", sha256.Sum256(l.identity.root)) {
		http.Error(w, "Hãy bật LAN và tải chứng chỉ trên PC.", 403)
		return
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"ChatAI-LAN-%s.cer\"", l.identity.ip))
	w.Header().Set("Content-Type", "application/pkix-cert")
	_, _ = w.Write(l.identity.root)
}
