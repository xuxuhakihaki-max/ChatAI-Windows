package main

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"
)

// Opt in. Search result HTML only. No browser launch, no video or media request.
func TestNavigationLiveOptIn(t *testing.T) {
	if os.Getenv("CHATAI_NAV_LIVE") != "1" {
		t.Skip("requires network")
	}
	for _, q := range []quickIntent{{"play", "học Python cơ bản cho người mới"}, {"site", "NVIDIA"}, {"site", "kiểm tra tốc độ mạng"}} {
		v := navigation(context.Background(), webClient, q)
		u, e := url.Parse(v.link)
		if e != nil || u.Scheme != "https" {
			t.Fatal("no valid navigation path")
		}
		if q.app == "play" {
			if u.Path == "/watch" && validVideo.MatchString(u.Query().Get("v")) {
				t.Log("YouTube direct watch URL")
				continue
			}
			if u.Path != "/results" || u.Query().Get("search_query") != q.query {
				t.Error("bad video fallback")
			}
			t.Log("YouTube returned no usable renderer, results page fallback")
		} else if strings.HasSuffix(u.Hostname(), "duckduckgo.com") {
			if u.Query().Get("q") != q.query {
				t.Error("bad DuckDuckGo fallback")
			}
			t.Log(q.query, "DuckDuckGo search fallback")
		} else {
			t.Log(q.query, "first result", u.Hostname())
		}
	}
}
