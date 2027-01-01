package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Legacy clients expect the same empty JSON body for all three cases.
func TestWebUpstreamStatus(t *testing.T) {
	old := webClient
	defer func() { webClient = old }()
	for _, tc := range []struct {
		name   string
		err    error
		status string
	}{
		{"timeout", context.DeadlineExceeded, "unavailable"},
		{"disconnect", errors.New("connection failed"), "unavailable"},
		{"empty results", nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			webClient = &http.Client{Transport: searchFixture(func(*http.Request) (*http.Response, error) {
				if tc.err != nil {
					return nil, tc.err
				}
				return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/html"}}, Body: io.NopCloser(strings.NewReader("<html></html>"))}, nil
			})}
			r := httptest.NewRequest("POST", base+"/api/web", strings.NewReader("{\"query\":\"thời tiết\"}"))
			w := httptest.NewRecorder()
			webSearch(w, r)
			if w.Code != 200 || w.Header().Get("X-ChatAI-Web") != tc.status || strings.TrimSpace(w.Body.String()) != "{\"results\":[]}" {
				t.Fatalf("code %d header %q body %s", w.Code, w.Header().Get("X-ChatAI-Web"), w.Body)
			}
		})
	}
}
