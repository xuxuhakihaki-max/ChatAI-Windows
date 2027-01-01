package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

// Reproduce a transient link failure on a mirror that ignores Range. Do not
// require a real model or Internet access to exercise the Go download code.
func TestTransferKeepLongestPrefix(t *testing.T) {
	for _, body := range []string{"a", "abcdef", "abcdefghij"} {
		t.Run(fmt.Sprintf("received-%d", len(body)), func(t *testing.T) {
			testDir(t)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Range") != "bytes=5-" {
					t.Error("did not ask to resume")
				}
				w.Header().Set("Content-Length", "10")
				w.WriteHeader(200)
				io.WriteString(w, body)
			}))
			defer server.Close()
			file := asset{Name: "mẫu 1.gguf", URL: server.URL, Sha: fmt.Sprintf("%x", sha256.Sum256([]byte("abcdefghij"))), Size: 10}
			if err := os.WriteFile(file.path()+".part", []byte("abcde"), 0600); err != nil {
				t.Fatal(err)
			}
			err := prepare(context.Background(), model{Files: []asset{file}}, func(string, float64) {})
			path := file.path() + ".part"
			if len(body) == 10 {
				if err != nil {
					t.Fatal(err)
				}
				path = file.path()
			} else if err == nil {
				t.Fatal("promoted incomplete download")
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if want := "abcdefghij"[:max(5, len(body))]; string(got) != want {
				t.Fatalf("longest prefix lost, got %d, want %d", len(got), len(want))
			}
		})
	}
}
