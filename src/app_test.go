package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testDir(t *testing.T) {
	t.Helper()
	old := root
	root = t.TempDir()
	t.Cleanup(func() { root = old })
	if err := os.Mkdir(filepath.Join(root, "models"), 0700); err != nil {
		t.Fatal(err)
	}
}
func TestEngineFiles(t *testing.T) {
	rootBase, _ := filepath.Abs("..")
	prev := root
	root = rootBase
	defer func() { root = prev }()
	for _, gpu := range []bool{false, true} {
		if err := verifyEngine(context.Background(), gpu); err != nil {
			t.Fatal(err)
		}
	}
}
func TestResume(t *testing.T) {
	for _, kind := range []string{"range", "restart", "badRange", "badChecksum", "cancel"} {
		t.Run(kind, func(t *testing.T) {
			testDir(t)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Range") != "bytes=3-" {
					t.Errorf("wrong range")
				}
				switch kind {
				case "restart":
					io.WriteString(w, "abcdef")
				case "badRange":
					w.Header().Set("Content-Range", "bytes 0-2/6")
					w.WriteHeader(206)
					io.WriteString(w, "abc")
				default:
					w.Header().Set("Content-Range", "bytes 3-5/6")
					w.WriteHeader(206)
					if kind == "badChecksum" {
						io.WriteString(w, "aaa")
					} else {
						io.WriteString(w, "def")
					}
				}
			}))
			defer srv.Close()
			sha := sha256.Sum256([]byte("abcdef"))
			a := asset{Name: "mock.gguf", Sha: hex.EncodeToString(sha[:]), Size: 6, URL: srv.URL}
			os.WriteFile(a.path()+".part", []byte("abc"), 0600)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if kind == "cancel" {
				cancel()
			}
			err := prepare(ctx, model{Files: []asset{a}}, func(_ string, _ float64) {})
			good := kind == "range" || kind == "restart"
			if good != (err == nil) || good != (size(a.path()) == 6) {
				t.Fatalf("unexpected result: %v", err)
			}
			if good && check(ctx, a.path(), a.Sha) != nil {
				t.Fatal("content")
			}
		})
	}
}
func TestLocalRequests(t *testing.T) {
	a := &app{}
	for _, c := range []struct {
		method, host, origin, route string
		status                      int
	}{
		{"POST", addr, "https://example.org", "/api/start", 403},
		{"POST", addr, "", "/api/start", 403},
		{"GET", "example.org", "", "/api/status", 403},
		{"GET", addr, "", "/api/status", 200},
		{"POST", addr, base, "/api/start", 400},
		{"POST", addr, base, "/v1/chat/completions", 503},
		{"GET", addr, "", "/src/engine.json", 404},
	} {
		req := httptest.NewRequest(c.method, base+c.route, strings.NewReader("{}"))
		req.Host = c.host
		req.Header.Set("Origin", c.origin)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		a.ServeHTTP(w, req)
		if w.Code != c.status {
			t.Fatalf("%s %s returned %d", c.method, c.route, w.Code)
		}
	}
}
func TestWord(t *testing.T) {
	req := httptest.NewRequest("POST", base+"/api/docx", strings.NewReader(`{"text":"# Thử nghiệm\nA < B & C"}`))
	w := httptest.NewRecorder()
	word(w, req)
	b := w.Body.Bytes()
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := z.Open("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	defer doc.Close()
	d, _ := io.ReadAll(doc)
	if !bytes.Contains(d, []byte("A &lt; B &amp; C")) || !bytes.Contains(d, []byte("Thử nghiệm")) {
		t.Fatal("document content")
	}
}
