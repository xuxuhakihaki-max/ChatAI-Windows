package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func card(url, title, snippet string) string {
	return fmt.Sprintf("<a href=\"%s\" class='result__a'>%s</a><a class='result__snippet' href=\"%s\">%s</a>", url, title, url, snippet)
}
func TestWebParse(t *testing.T) {
	normal := card("//duckduckgo.com/l/?uddg=https%3A%2F%2Fbao.vn%2Ftin%3Fx%3D1%26y%3D2&amp;rut=a", "<b>Tin</b> &amp; công nghệ", "Hệ thống <b>thực</b> tế.")
	body := "<a href='https://ads.vn'>ignored</a>" + normal + normal
	for _, bad := range []string{"javascript:alert(1)", "http://bad.com", "https://127.0.0.1/x", "https://localhost/a", "https://u:p@example.org", "https://duckduckgo.com/y.js?a=foo", "//bad.example/a", "data:text/plain,foo", "https://x.local/", "https://x.com:9090/test"} {
		body += card(bad, "advert", "do not display")
	}
	for i := range 7 {
		body += card(fmt.Sprintf("https://site%d.vn/tin", i), strings.Repeat("ữ", 150), fmt.Sprint(i, strings.Repeat("Ả", 400)))
	}
	hits := parseResults([]byte(body))
	if len(hits) != 4 || hits[0].Title != "Tin & công nghệ" || hits[0].URL != "https://bao.vn/tin?x=1&y=2" || hits[0].Text != "Hệ thống thực tế." || len([]rune(hits[1].Text)) != 360 || len([]rune(hits[1].Title)) != 120 {
		t.Fatal(hits)
	}
	if len(parseResults([]byte("challenge page: no result"))) != 0 {
		t.Fatal("unexpected results")
	}
}

type searchFixture func(*http.Request) (*http.Response, error)

func (f searchFixture) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestWebPrivacyAndFallback(t *testing.T) {
	old := webClient
	defer func() { webClient = old }()
	calls := 0
	webClient = &http.Client{Transport: searchFixture(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Host != "html.duckduckgo.com" || r.URL.Query().Get("q") != "giá vàng" || r.URL.Query().Get("df") != "d" || r.Header.Get("X-ChatAI-Session") != "" || r.Header.Get("Authorization") != "" || r.Header.Get("Origin") != "" || r.Header.Get("Cookie") != "" {
			t.Error("non-query data sent")
		}
		return nil, errors.New("disconnected")
	})}
	a := &app{s: state{Phase: "ready", ID: "mini", Session: "new"}}
	post := func(payload, session string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", base+"/api/web", strings.NewReader(payload))
		r.Header.Set("Origin", base)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-ChatAI-Session", session)
		r.Header.Set("X-ChatAI-Model", "mini")
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		return w
	}
	good := "{\"query\":\"giá vàng\",\"period\":\"d\"}"
	if post(good, "old").Code != 409 {
		t.Fatal("stale request forwarded")
	}
	for _, bad := range []string{"{}", "{\"query\":\"today abc@local.test\"}", "{\"query\":\"test\",\"files\":[]}", "{\"query\":\"https://abc.org\"}", "{\"query\":\"số 0901234567\"}", "{\"query\":\"mật khẩu 123\"}"} {
		if post(bad, "new").Code != 400 {
			t.Fatal(bad)
		}
	}
	w := post(good, "new")
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != "{\"results\":[]}" || calls != 1 {
		t.Fatalf("fallback %d / %s calls %d", w.Code, w.Body.String(), calls)
	}
}
func TestWebCancelAndSize(t *testing.T) {
	c := &http.Client{Transport: searchFixture(func(r *http.Request) (*http.Response, error) { <-r.Context().Done(); return nil, r.Context().Err() })}
	ctx, stop := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer stop()
	start := time.Now()
	if _, err := searchWeb(ctx, c, webInput{Query: "tin mới"}); err == nil || time.Since(start) > time.Second {
		t.Fatal("deadline")
	}
	c.Transport = searchFixture(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/html; charset=utf-8"}}, Body: io.NopCloser(strings.NewReader(strings.Repeat("z", maxWebPage+1)))}, nil
	})
	if _, err := searchWeb(context.Background(), c, webInput{Query: "tin mới"}); err == nil {
		t.Fatal("size limit")
	}
}
func TestWebLive(t *testing.T) {
	if os.Getenv("CHATAI_LIVE_WEB") != "1" {
		t.Skip("opt-in public synthetic queries")
	}
	for _, in := range []webInput{{true, "công nghệ Việt Nam", "w"}, {false, "thời tiết Hà Nội hôm nay", ""}, {false, "giá vàng Việt Nam hôm nay", "d"}} {
		func() {
			ctx, cancel := context.WithTimeout(context.Background(), searchDeadline)
			defer cancel()
			start := time.Now()
			hits, err := searchWeb(ctx, webClient, in)
			t.Log(in.Query, len(hits), time.Since(start).Round(time.Millisecond), err)
			if len(hits) < 3 || len(hits) > 4 {
				t.Error("too few or too many results")
			}
			for _, hit := range hits {
				t.Log(strings.Split(hit.URL, "/")[2])
			}
		}()
	}
}

func TestWebNews(t *testing.T) {
	now := time.Date(2026, 12, 29, 14, 0, 0, 0, time.UTC)
	item := func(title, link, paper string, hours int) string {
		return fmt.Sprintf("<item><title>%s - %s</title><source>%s</source><link>%s</link><pubDate>%s</pubDate></item>", title, paper, paper, link, now.Add(-time.Duration(hours)*time.Hour).Format(http.TimeFormat))
	}
	prefix := "https://news.google.com/rss/articles/"
	first := item("Tin một", prefix+"a", "Báo A", 2)
	rss := "<rss><channel>" + first + first + item("Cũ", prefix+"b", "Báo B", 25) + item("Sai liên kết", "https://news.google.com.example.com/rss/articles/fake", "Báo C", 1) + item("Tương lai", prefix+"x", "Báo Z", -6) + item("Tin hai", prefix+"good", "Báo D", 8) + "</channel></rss>"
	results := parseNews([]byte(rss), now, "d")
	if len(results) != 2 || results[0].Title != "Tin một" || !strings.Contains(results[0].Text, "29/12/2026 19:00") || results[1].URL != prefix+"good" {
		t.Fatal(results)
	}
	if len(parseNews([]byte(rss), now, "w")) != 3 || len(parseNews([]byte("bad xml"), now, "d")) != 0 {
		t.Fatal("RSS time range or parsing")
	}
}
