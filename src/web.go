package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
)

// This client can only connect to the two fixed search services. It neither
// follows redirects nor visits result URLs, sends cookies or stores queries.
const searchPage = "https://html.duckduckgo.com/html/"
const maxWebResults = 4
const maxWebPage = 768 << 10
const searchDeadline = 7 * time.Second

var webClient = &http.Client{
	Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, TLSHandshakeTimeout: 4 * time.Second,
		ResponseHeaderTimeout: 6 * time.Second, MaxResponseHeaderBytes: 65536,
		MaxConnsPerHost: 3, IdleConnTimeout: 30 * time.Second},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

type webInput struct {
	News   bool   `json:"news,omitempty"`
	Query  string `json:"query"`
	Period string `json:"period"`
}
type webItem struct {
	Publisher string `json:"publisher,omitempty"`
	Published string `json:"published,omitempty"`
	Title     string `json:"title"`
	URL       string `json:"url"`
	Text      string `json:"text"`
}
type webResponse struct {
	Results []webItem `json:"results"`
}

var privateText = regexp.MustCompile("(?i)(@|://|www\\.|(?:[0-9][ .-]?){8}|(?:api[ _-]?key|api token|bearer |secret key|password|mật khẩu|cccd|cmnd|số tài khoản|mã otp|private key|sk-[a-z0-9_-]{8}))")

func permittedQuery(s string) bool {
	return s != "" && utf8.RuneCountInString(s) <= 180 && !privateText.MatchString(s) &&
		!strings.ContainsAny(s, "<>\\{}") && strings.IndexFunc(s, unicode.IsControl) < 0
}

func webSearch(w http.ResponseWriter, r *http.Request) {
	var in webInput
	d := json.NewDecoder(io.LimitReader(r.Body, 2048))
	d.DisallowUnknownFields()
	if d.Decode(&in) != nil || d.Decode(&struct{}{}) != io.EOF {
		http.Error(w, "Truy vấn không hợp lệ.", http.StatusBadRequest)
		return
	}
	in.Query = strings.TrimSpace(in.Query)
	if !permittedQuery(in.Query) || (in.Period != "" && in.Period != "d" && in.Period != "w" && in.Period != "m") {
		http.Error(w, "Truy vấn không hợp lệ.", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), searchDeadline)
	defer cancel()
	// Failure is data, not a failed conversation. Do not echo query strings,
	// provider HTML, or an error page back to the model.
	hits, err := searchWeb(ctx, webClient, in)
	if ctx.Err() != nil || err != nil {
		// Keep the established JSON contract. An empty successful search
		// and an unavailable upstream need distinct labels in the UI.
		w.Header().Set("X-ChatAI-Web", "unavailable")
		hits = nil
	}
	if hits == nil {
		hits = []webItem{}
	}
	if r.Context().Err() == nil {
		send(w, webResponse{hits})
	}
}

func searchWeb(ctx context.Context, client *http.Client, in webInput) ([]webItem, error) {
	q := url.Values{"q": {in.Query}, "kl": {"vn-vi"}}
	if in.Period != "" {
		q.Set("df", in.Period)
	}
	target := searchPage + "?" + q.Encode()
	if in.News {
		target = newsURL(in.Query, in.Period)
	}
	req, err := http.NewRequestWithContext(ctx, "GET", target, nil)
	if err != nil {
		return nil, err
	}
	if in.News {
		req.Header.Set("Accept", "application/rss+xml, application/xml, text/xml")
	} else {
		req.Header.Set("Accept", "text/html")
	}
	req.Header.Set("Accept-Language", "vi-VN,vi;q=0.9,en;q=0.5")
	req.Header.Set("User-Agent", "ChatAI-Windows/1.2.3 (personal local assistant)")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	mime, _, _ := strings.Cut(strings.ToLower(resp.Header.Get("Content-Type")), ";")
	valid := mime == "text/html"
	if in.News {
		valid = mime == "application/rss+xml" || mime == "application/xml" || mime == "text/xml"
	}
	if resp.StatusCode != http.StatusOK || !valid {
		return nil, errors.New("web unavailable")
	}
	page, err := io.ReadAll(io.LimitReader(resp.Body, maxWebPage+1))
	if err != nil || len(page) > maxWebPage {
		return nil, errors.New("web response incomplete")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if in.News {
		return parseNews(page, time.Now(), in.Period), nil
	}
	return parseResults(page), nil
}

// Extract only public HTTPS destinations from normal result links. The
// provider's advertising and click-tracking endpoints are never returned.
func destination(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	if u.Path == "/l/" && (host == "duckduckgo.com" || host == "html.duckduckgo.com" || host == "www.duckduckgo.com" || host == "" && strings.HasPrefix(raw, "/l/")) {
		u, err = url.Parse(u.Query().Get("uddg"))
		if err != nil {
			return ""
		}
	}
	host = strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if u.Scheme != "https" || u.User != nil || u.Port() != "" && u.Port() != "443" || !strings.Contains(host, ".") || net.ParseIP(host) != nil ||
		len(host) > 253 || strings.ContainsAny(host, "\\% \t\r\n:") || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") || strings.HasSuffix(host, ".localhost") ||
		host == "duckduckgo.com" || strings.HasSuffix(host, ".duckduckgo.com") || strings.ContainsAny(raw, "\\\t\r\n") {
		return ""
	}
	u.Fragment = ""
	if len(u.String()) > 2400 {
		return ""
	}
	return u.String()
}
func clipped(text string, n int) string {
	text = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return ' '
		}
		return r
	}, text)
	words := strings.Fields(text)
	s := strings.Join(words, " ")
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return strings.TrimSpace(string(r[:n-1])) + "…"
}
func parseResults(body []byte) []webItem {
	z := html.NewTokenizer(bytes.NewReader(body))
	z.SetMaxBuf(96 << 10)
	var out []webItem
	var pending webItem
	seen := map[string]bool{}
	perHost := map[string]int{}
	for {
		typ := z.Next()
		if typ == html.ErrorToken {
			break
		}
		if typ != html.StartTagToken {
			continue
		}
		tok := z.Token()
		if tok.Data != "a" {
			continue
		}
		class, href := "", ""
		for _, attr := range tok.Attr {
			if attr.Key == "class" {
				class = " " + strings.Join(strings.Fields(attr.Val), " ") + " "
			}
			if attr.Key == "href" {
				href = attr.Val
			}
		}
		title := strings.Contains(class, " result__a ")
		if !title && !strings.Contains(class, " result__snippet ") {
			continue
		}
		var plain strings.Builder
		for {
			kind := z.Next()
			if kind == html.ErrorToken {
				return out
			}
			if kind == html.EndTagToken && z.Token().Data == "a" {
				break
			}
			if kind == html.TextToken && plain.Len() < 4096 {
				plain.Write(z.Text())
			}
		}
		link := destination(href)
		if title {
			pending = webItem{Title: clipped(plain.String(), 120), URL: link}
			continue
		}
		item := pending
		pending = webItem{}
		if item.URL == "" || item.Title == "" || seen[item.URL] || href != "" && item.URL != link {
			continue
		}
		item.Text = clipped(plain.String(), 360)
		u, _ := url.Parse(item.URL)
		h := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
		if item.Text == "" || seen["text:"+item.Text] || perHost[h] >= 2 {
			continue
		}
		perHost[h]++
		seen[item.URL] = true
		seen["text:"+item.Text] = true
		out = append(out, item)
		// Retain provider ranking. Only the first four distinct results are
		// exposed to the application. No link is visited to get a summary.
		if len(out) == maxWebResults {
			break
		}
	}
	return out
}
